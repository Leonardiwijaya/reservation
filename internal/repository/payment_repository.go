package repository

import (
	"context"
	"database/sql"
	"errors"
	"reservation/internal/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrPaymentNotPayable = errors.New("payment is not payable")
var ErrPaymentNotRefundable = errors.New("payment is not refundable")

type PaymentRepository struct {
	db    *gorm.DB
	sqlDB *sql.DB
}

type PaymentFilter struct {
	UserID string
	Page   int
	Limit  int
	Offset int
	Status string
}

type PaymentSummary struct {
	TotalTransactions   int     `json:"total_transactions"`
	TotalPaid           int     `json:"total_paid"`
	TotalRefunded       int     `json:"total_refunded"`
	TotalPending        int     `json:"total_pending"`
	TotalFailed         int     `json:"total_failed"`
	GrossRevenue        float64 `json:"gross_revenue"`
	TotalRefundedAmount float64 `json:"total_refunded_amount"`
	NetRevenue          float64 `json:"net_revenue"`
}

type PaymentReconciliation struct {
	PaymentID     string `json:"payment_id"`
	BookingID     string `json:"booking_id"`
	UserID        string `json:"user_id"`
	PaymentStatus string `json:"payment_status"`
	BookingStatus string `json:"booking_status"`
	Issue         string `json:"issue"`
}

func (r *PaymentRepository) FindAll(ctx context.Context, filter PaymentFilter) ([]model.Payment, error) {
	query := `
        SELECT
            p.id,
            p.booking_id,
            p.amount,
            p.method,
            p.status,
            p.paid_at,
			p.refunded_at,
			p.refunded_by,
            p.created_at,
            p.updated_at
        FROM payments p
        JOIN bookings b ON b.id = p.booking_id
        WHERE b.user_id = $1
        AND ($2 = '' OR p.status = $2)
        ORDER BY p.created_at DESC, p.id DESC
        LIMIT $3 OFFSET $4
    `

	rows, err := r.sqlDB.QueryContext(
		ctx,
		query,
		filter.UserID,
		filter.Status,
		filter.Limit,
		filter.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	payments := make([]model.Payment, 0)

	for rows.Next() {
		var payment model.Payment

		if err := rows.Scan(
			&payment.ID,
			&payment.BookingID,
			&payment.Amount,
			&payment.Method,
			&payment.Status,
			&payment.PaidAt,
			&payment.RefundedAt,
			&payment.RefundedBy,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		); err != nil {
			return nil, err
		}

		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return payments, nil
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	return &PaymentRepository{
		db:    db,
		sqlDB: sqlDB,
	}
}

func (r *PaymentRepository) FindByID(ctx context.Context, id string, userID string) (*model.Payment, error) {
	var payment model.Payment

	err := r.sqlDB.QueryRowContext(ctx, `
        SELECT
            p.id,
            p.booking_id,
            p.amount,
            p.method,
            p.status,
            p.paid_at,
			p.refunded_at,
			p.refunded_by,
            p.created_at,
            p.updated_at
        FROM payments p
        JOIN bookings b ON b.id = p.booking_id
        WHERE p.id = $1
          AND b.user_id = $2
    `, id, userID).Scan(
		&payment.ID,
		&payment.BookingID,
		&payment.Amount,
		&payment.Method,
		&payment.Status,
		&payment.PaidAt,
		&payment.RefundedAt,
		&payment.RefundedBy,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &payment, nil
}

func (r *PaymentRepository) Pay(ctx context.Context, id string, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var payment model.Payment

		// 1. Lock payment
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&payment, "id = ?", id).Error; err != nil {
			return err
		}

		// 2. Lock booking and verify ownership
		var booking model.Booking

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&booking, "id = ? AND user_id = ?", payment.BookingID, userID).Error; err != nil {
			return err
		}

		// 3. Check payment and booking status
		if payment.Status != model.PaymentStatusPending ||
			booking.Status != model.BookingStatusPending {
			return ErrPaymentNotPayable
		}

		// 4. Check booking expiration
		var expired bool

		if err := tx.Raw(`
            SELECT expires_at IS NULL OR expires_at <= NOW()
            FROM bookings
            WHERE id = ?
        `, booking.ID).Scan(&expired).Error; err != nil {
			return err
		}

		if expired {
			return ErrPaymentNotPayable
		}

		// 5. Mark payment as paid
		if err := tx.Model(&payment).Updates(map[string]interface{}{
			"status":     model.PaymentStatusPaid,
			"paid_at":    gorm.Expr("NOW()"),
			"updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
			return err
		}

		// 6. Confirm booking
		if err := tx.Model(&booking).Updates(map[string]interface{}{
			"status":     model.BookingStatusConfirmed,
			"updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *PaymentRepository) Count(ctx context.Context, filter PaymentFilter) (int, error) {
	var total int

	query := `
        SELECT COUNT(*)
        FROM payments p
        JOIN bookings b ON b.id = p.booking_id
        WHERE b.user_id = $1
        AND ($2 = '' OR p.status = $2)
    `

	err := r.sqlDB.QueryRowContext(
		ctx,
		query,
		filter.UserID,
		filter.Status,
	).Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (r *PaymentRepository) AdminFindAll(ctx context.Context, filter PaymentFilter) ([]model.Payment, error) {
	query := `
        SELECT
            p.id,
            p.booking_id,
            p.amount,
            p.method,
            p.status,
            p.paid_at,
			P.refunded_at,
			P.refunded_by,
            p.created_at,
            p.updated_at
        FROM payments p
        WHERE ($1 = '' OR p.status = $1)
        ORDER BY p.created_at DESC, p.id DESC
        LIMIT $2 OFFSET $3
    `

	rows, err := r.sqlDB.QueryContext(
		ctx,
		query,
		filter.Status,
		filter.Limit,
		filter.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	payments := make([]model.Payment, 0)

	for rows.Next() {
		var payment model.Payment

		if err := rows.Scan(
			&payment.ID,
			&payment.BookingID,
			&payment.Amount,
			&payment.Method,
			&payment.Status,
			&payment.PaidAt,
			&payment.RefundedAt,
			&payment.RefundedBy,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		); err != nil {
			return nil, err
		}

		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return payments, nil
}

func (r *PaymentRepository) AdminCount(ctx context.Context, filter PaymentFilter) (int, error) {
	var total int

	query := `
        SELECT COUNT(*)
        FROM payments p
        WHERE ($1 = '' OR p.status = $1)
    `

	err := r.sqlDB.QueryRowContext(
		ctx,
		query,
		filter.Status,
	).Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (r *PaymentRepository) AdminFindByID(ctx context.Context, id string) (*model.Payment, error) {
	var payment model.Payment

	err := r.sqlDB.QueryRowContext(ctx, `
        SELECT
            id,
            booking_id,
            amount,
            method,
            status,
            paid_at,
			refunded_at,
			refunded_by,
            created_at,
            updated_at
        FROM payments
        WHERE id = $1
    `, id).Scan(
		&payment.ID,
		&payment.BookingID,
		&payment.Amount,
		&payment.Method,
		&payment.Status,
		&payment.PaidAt,
		&payment.RefundedAt,
		&payment.RefundedBy,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &payment, nil
}

func (r *PaymentRepository) Refund(ctx context.Context, paymentID, adminID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var payment model.Payment

		if err := tx.First(&payment, "id = ?", paymentID).Error; err != nil {
			return err
		}

		var booking model.Booking

		if err := tx.First(&booking, "id = ?", payment.BookingID).Error; err != nil {
			return err
		}

		if payment.Status != model.PaymentStatusPaid {
			return ErrPaymentNotRefundable
		}

		if booking.Status != model.BookingStatusCancelled {
			return ErrPaymentNotRefundable
		}

		if err := tx.Model(&payment).Updates(map[string]interface{}{
			"status":      model.PaymentStatusRefunded,
			"refunded_at": time.Now(),
			"refunded_by": adminID,
			"updated_at":  time.Now(),
		}).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *PaymentRepository) GetSummary(
	ctx context.Context,
	startDate, endDate string,
) (*PaymentSummary, error) {
	var summary PaymentSummary

	err := r.sqlDB.QueryRowContext(ctx, `
		SELECT
			COUNT(*) AS total_transactions,
			COUNT(*) FILTER (WHERE status = 'paid') AS total_paid,
			COUNT(*) FILTER (WHERE status = 'refunded') AS total_refunded,
			COUNT(*) FILTER (WHERE status = 'pending') AS total_pending,
			COUNT(*) FILTER (WHERE status = 'failed') AS total_failed,
			COALESCE(SUM(amount) FILTER (WHERE status IN ('paid', 'refunded')), 0) AS gross_revenue,
			COALESCE(SUM(amount) FILTER (WHERE status = 'refunded'), 0) AS total_refunded_amount,
			COALESCE(SUM(amount) FILTER (WHERE status = 'paid'), 0) AS net_revenue
		FROM payments
		WHERE
			($1 = '' OR created_at >= $1::date)
			AND ($2 = '' OR created_at < ($2::date + INTERVAL '1 day'))
	`,
		startDate,
		endDate,
	).Scan(
		&summary.TotalTransactions,
		&summary.TotalPaid,
		&summary.TotalRefunded,
		&summary.TotalPending,
		&summary.TotalFailed,
		&summary.GrossRevenue,
		&summary.TotalRefundedAmount,
		&summary.NetRevenue,
	)

	if err != nil {
		return nil, err
	}

	return &summary, nil
}

func (r *PaymentRepository) GetReconciliation(ctx context.Context) ([]PaymentReconciliation, error) {
	rows, err := r.sqlDB.QueryContext(ctx, `
		SELECT
			p.id,
			p.booking_id,
			b.user_id,
			p.status,
			b.status,
			CASE
				WHEN p.status = 'pending' AND b.status != 'pending'
					THEN 'pending payment with non-pending booking'
				WHEN p.status = 'paid' AND b.status = 'cancelled'
					THEN 'cancelled booking with paid payment - refund required'
				WHEN p.status = 'refunded' AND b.status != 'cancelled'
					THEN 'refunded payment with non-cancelled booking'
				WHEN p.status = 'expired' AND b.status != 'cancelled'
					THEN 'expired payment with non-cancelled booking'
				WHEN p.status = 'failed' AND b.status IN ('confirmed', 'completed')
					THEN 'failed payment with confirmed or completed booking'
			END AS issue
		FROM payments p
		JOIN bookings b ON b.id = p.booking_id
		WHERE
			(p.status = 'pending' AND b.status != 'pending')
			OR (p.status = 'paid' AND b.status = 'cancelled')
			OR (p.status = 'refunded' AND b.status != 'cancelled')
			OR (p.status = 'expired' AND b.status != 'cancelled')
			OR (p.status = 'failed' AND b.status IN ('confirmed', 'completed'))
		ORDER BY p.created_at DESC
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reconciliations := make([]PaymentReconciliation, 0)

	for rows.Next() {
		var item PaymentReconciliation

		if err := rows.Scan(
			&item.PaymentID,
			&item.BookingID,
			&item.UserID,
			&item.PaymentStatus,
			&item.BookingStatus,
			&item.Issue,
		); err != nil {
			return nil, err
		}

		reconciliations = append(reconciliations, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reconciliations, nil
}
