package repository

import (
	"context"
	"database/sql"
	"reservation/internal/model"

	"gorm.io/gorm"
)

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

func (r *BookingRepository) Create(ctx context.Context, booking *model.Booking) error {
	return r.db.WithContext(ctx).Create(booking).Error
}

func (r *BookingRepository) FindAll(ctx context.Context, filter BookingFilter) ([]model.Booking, error) {
	query := `
        SELECT id, room_id, user_id, check_in, check_out,
               status, created_at, updated_at
        FROM bookings
        WHERE user_id = $1 and ($2 = '' OR status = $2)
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

func (r *BookingRepository) FindByID(ctx context.Context, id string, userID string) (*model.Booking, error) {
	var booking model.Booking

	err := r.sqlDB.QueryRowContext(ctx, `
		SELECT
			id,
			room_id,
			user_id,
			check_in,
			check_out,
			status,
			created_at,
			updated_at
		FROM bookings
		WHERE id = $1 and user_id = $2
	`, id, userID).Scan(
		&booking.ID,
		&booking.RoomID,
		&booking.UserID,
		&booking.CheckIn,
		&booking.CheckOut,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &booking, nil
}

func (r *BookingRepository) Update(ctx context.Context, booking *model.Booking, userID string) error {
	result := r.db.WithContext(ctx).Model(&model.Booking{}).
		Where("id = ? and user_id = ?", booking.ID, userID).
		Updates(map[string]interface{}{
			"room_id":   booking.RoomID,
			"check_in":  booking.CheckIn,
			"check_out": booking.CheckOut,
			"status":    booking.Status,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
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
        WHERE user_id = $1 and ($2 = '' OR status = $2)
    `, filter.UserID, filter.Status).Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}
