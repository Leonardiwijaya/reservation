package repository

import (
	"context"
	"database/sql"
	"errors"
	"reservation/internal/model"
	"reservation/internal/response"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrRoomUnavailable = errors.New("room is not available")
var ErrInvalidBookingStatusTransition = errors.New("invalid booking status transition")
var ErrBookingNotReschedulable = errors.New("booking cannot be rescheduled")
var ErrBookingCancellationNotAllowed = errors.New("booking cancellation not allowed")

type BookingRepository struct {
	db    *gorm.DB
	sqlDB *sql.DB
}

type BookingFilter struct {
	UserID string
	Page   int
	Limit  int
	Offset int
	Status string
}

func NewBookingRepository(db *gorm.DB) *BookingRepository {
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	return &BookingRepository{
		db:    db,
		sqlDB: sqlDB,
	}
}

func (r *BookingRepository) FindAll(ctx context.Context, filter BookingFilter) ([]model.Booking, error) {
	query := `
        SELECT id, room_id, user_id, check_in, check_out,
               status, expires_at, created_at, updated_at
        FROM bookings
		WHERE user_id = COALESCE(NULLIF($1, '')::uuid, user_id)
		AND ($2 = '' OR status = $2)
        ORDER BY created_at DESC, id DESC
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

	bookings := make([]model.Booking, 0)

	for rows.Next() {
		var booking model.Booking

		if err := rows.Scan(
			&booking.ID,
			&booking.RoomID,
			&booking.UserID,
			&booking.CheckIn,
			&booking.CheckOut,
			&booking.Status,
			&booking.ExpiresAt,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		); err != nil {
			return nil, err
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (r *BookingRepository) FindByID(ctx context.Context, id string, userID string) (*response.BookingDetail, error) {
	var booking response.BookingDetail

	err := r.sqlDB.QueryRowContext(ctx, `
		SELECT
			b.id,
			b.user_id,
			b.status,
			b.check_in,
			b.check_out,
			b.created_at,
			r.id,
			r.room_number,
			r.name,
			r.price_per_night,
			rt.id,
			rt.name
		FROM bookings b
		JOIN rooms r ON r.id = b.room_id
		JOIN room_types rt ON rt.id = r.room_type_id
		WHERE b.id = $1 AND b.user_id = COALESCE(NULLIF($2, '')::uuid, b.user_id)
	`,
		id,
		userID,
	).Scan(
		&booking.ID,
		&booking.UserID,
		&booking.Status,
		&booking.CheckIn,
		&booking.CheckOut,
		&booking.CreatedAt,
		&booking.Room.ID,
		&booking.Room.RoomNumber,
		&booking.Room.Name,
		&booking.Room.PricePerNight,
		&booking.Room.RoomType.ID,
		&booking.Room.RoomType.Name,
	)

	if err != nil {
		return nil, err
	}

	return &booking, nil
}

func (r *BookingRepository) Create(ctx context.Context, booking *model.Booking, paymentMethod string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock room and get its price
		var room struct {
			Status        string
			PricePerNight float64
		}

		err := tx.Raw(`
			SELECT status, price_per_night
			FROM rooms
			WHERE id = ?
			FOR UPDATE
		`, booking.RoomID).Scan(&room).Error

		if err != nil {
			return err
		}

		// 2. Check room operational status
		if room.Status != "available" {
			return ErrRoomUnavailable
		}

		// 3. Check overlapping bookings
		var hasOverlap bool

		err = tx.Raw(`
			SELECT EXISTS (
				SELECT 1
				FROM bookings
				WHERE room_id = ?
				AND (
					status = 'confirmed'
					OR (
						status = 'pending'
						AND expires_at > NOW()
					)
				)
				AND check_in < ?
				AND check_out > ?
			)
		`, booking.RoomID, booking.CheckOut, booking.CheckIn).Scan(&hasOverlap).Error

		if err != nil {
			return err
		}

		if hasOverlap {
			return ErrRoomUnavailable
		}

		// 4. Calculate payment amount
		nights := int(booking.CheckOut.Sub(booking.CheckIn).Hours() / 24)
		amount := room.PricePerNight * float64(nights)

		// 5. Create booking
		if err := tx.Create(booking).Error; err != nil {
			return err
		}

		// 6. Create payment
		payment := model.Payment{
			BookingID: booking.ID,
			Amount:    amount,
			Method:    paymentMethod,
			Status:    model.PaymentStatusPending,
		}

		if err := tx.Create(&payment).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *BookingRepository) Update(ctx context.Context, booking *model.Booking, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock booking dan pastikan booking milik user
		var current model.Booking

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", booking.ID, userID).
			First(&current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return sql.ErrNoRows
			}

			return err
		}

		// 2. Pastikan booking masih boleh diubah
		if current.Status != model.BookingStatusPending &&
			current.Status != model.BookingStatusConfirmed {
			return ErrBookingNotReschedulable
		}

		if current.Status == model.BookingStatusPending {
			if current.ExpiresAt == nil || !current.ExpiresAt.After(time.Now()) {
				return ErrBookingNotReschedulable
			}
		}

		// 3. Lock kamar tujuan
		var roomStatus string

		err := tx.Raw(`
            SELECT status
            FROM rooms
            WHERE id = ?
            FOR UPDATE
        `, booking.RoomID).Row().Scan(&roomStatus)

		if err != nil {
			return err
		}

		if roomStatus != "available" {
			return ErrRoomUnavailable
		}

		// 4. Periksa booking yang bentrok
		var hasOverlap bool

		err = tx.Raw(`
            SELECT EXISTS (
                SELECT 1
                FROM bookings
                WHERE room_id = ?
                  AND id != ?
                  AND (
                      status = 'confirmed'
                      OR (
                          status = 'pending'
                          AND expires_at > NOW()
                      )
                  )
                  AND check_in < ?
                  AND check_out > ?
            )
        `,
			booking.RoomID,
			booking.ID,
			booking.CheckOut,
			booking.CheckIn,
		).Scan(&hasOverlap).Error

		if err != nil {
			return err
		}

		if hasOverlap {
			return ErrRoomUnavailable
		}

		// 5. Update booking
		return tx.Model(&current).Updates(map[string]interface{}{
			"room_id":   booking.RoomID,
			"check_in":  booking.CheckIn,
			"check_out": booking.CheckOut,
		}).Error
	})
}

func (r *BookingRepository) Delete(ctx context.Context, id string, userID string) error {
	result := r.db.WithContext(ctx).Delete(&model.Booking{}, "id = ? and user_id = ?", id, userID)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *BookingRepository) Count(ctx context.Context, filter BookingFilter) (int, error) {
	var total int

	err := r.sqlDB.QueryRowContext(ctx, `
        SELECT COUNT(*)
        FROM bookings
        WHERE user_id = COALESCE(NULLIF($1, '')::uuid, user_id)
  		AND ($2 = '' OR status = $2)
    `, filter.UserID, filter.Status).Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (r *BookingRepository) CancelBooking(ctx context.Context, id string, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var booking model.Booking

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", id, userID).
			First(&booking).Error; err != nil {
			return err
		}

		if booking.Status == model.BookingStatusConfirmed {
			var checkInStarted bool

			if err := tx.Raw(`
                SELECT check_in <= CURRENT_DATE
                FROM bookings
                WHERE id = ?
            `, booking.ID).Scan(&checkInStarted).Error; err != nil {
				return err
			}

			if checkInStarted {
				return ErrBookingCancellationNotAllowed
			}
		}

		if err := tx.Model(&booking).
			Update("status", model.BookingStatusCancelled).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.Payment{}).
			Where("booking_id = ? AND status = ?", booking.ID, model.PaymentStatusPending).
			Updates(map[string]interface{}{
				"status":     model.PaymentStatusExpired,
				"updated_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *BookingRepository) CancelBookingByAdmin(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var booking model.Booking

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&booking, "id = ?", id).Error; err != nil {
			return err
		}

		if booking.Status != model.BookingStatusPending &&
			booking.Status != model.BookingStatusConfirmed {
			return ErrInvalidBookingStatusTransition
		}

		if err := tx.Model(&booking).
			Update("status", model.BookingStatusCancelled).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.Payment{}).
			Where("booking_id = ? AND status = ?", booking.ID, model.PaymentStatusPending).
			Updates(map[string]interface{}{
				"status":     model.PaymentStatusExpired,
				"updated_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *BookingRepository) ExpirePendingBookings(ctx context.Context) (int64, error) {
	var bookingIDs []string

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Ambil booking yang sudah expired dan lock row-nya
		if err := tx.
			Model(&model.Booking{}).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(
				"status = ? AND expires_at IS NOT NULL AND expires_at <= NOW()",
				model.BookingStatusPending,
			).
			Order("id ASC").
			Pluck("id", &bookingIDs).Error; err != nil {
			return err
		}

		if len(bookingIDs) == 0 {
			return nil
		}

		// 2. Ubah booking menjadi cancelled
		if err := tx.Model(&model.Booking{}).
			Where("id IN ?", bookingIDs).
			Update("status", model.BookingStatusCancelled).Error; err != nil {
			return err
		}

		// 3. Ubah payment pending menjadi expired
		if err := tx.Model(&model.Payment{}).
			Where(
				"booking_id IN ? AND status = ?",
				bookingIDs,
				model.PaymentStatusPending,
			).
			Updates(map[string]interface{}{
				"status":     model.PaymentStatusExpired,
				"updated_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return 0, err
	}

	return int64(len(bookingIDs)), nil
}

func (r *BookingRepository) CompleteBookings(ctx context.Context) (int64, error) {
	var bookingIDs []string

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock confirmed bookings that have completed their stay
		if err := tx.
			Model(&model.Booking{}).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(
				"status = ? AND check_out < CURRENT_DATE",
				model.BookingStatusConfirmed,
			).
			Order("id ASC").
			Pluck("id", &bookingIDs).Error; err != nil {
			return err
		}

		if len(bookingIDs) == 0 {
			return nil
		}

		// 2. Update booking status
		if err := tx.Model(&model.Booking{}).
			Where("id IN ?", bookingIDs).
			Update("status", model.BookingStatusCompleted).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return 0, err
	}

	return int64(len(bookingIDs)), nil
}
