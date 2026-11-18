package repository

import (
	"context"
	"database/sql"
	"reservation/internal/model"
	"time"

	"gorm.io/gorm"
)

type RoomRepository struct {
	db    *gorm.DB
	sqlDB *sql.DB
}

type RoomFilter struct {
	Page       int
	Limit      int
	Offset     int
	RoomTypeID string
	MinPrice   *float64
	MaxPrice   *float64
	Search     string
	Status     string
	CheckIn    *time.Time
	CheckOut   *time.Time
}

func NewRoomRepository(db *gorm.DB) *RoomRepository {
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	return &RoomRepository{
		db:    db,
		sqlDB: sqlDB,
	}
}

func (r *RoomRepository) FindAll(ctx context.Context, filter RoomFilter) ([]model.Room, error) {
	query := `
        SELECT *
        FROM rooms
        WHERE ($1 = '' OR room_type_id = $1::uuid)
          AND ($2::numeric IS NULL OR price_per_night >= $2)
          AND ($3::numeric IS NULL OR price_per_night <= $3)
          AND (
              $4 = ''
              OR room_number ILIKE '%' || $4 || '%'
              OR name ILIKE '%' || $4 || '%'
          )
          AND ($5 = '' OR status = $5)
		  AND (
    		$6::date IS NULL OR NOT EXISTS (
				SELECT 1
				FROM bookings b
				WHERE b.room_id = rooms.id
				AND b.status IN ('pending', 'confirmed')
				AND (
					b.status = 'confirmed'
					OR b.expires_at > NOW()
				)
				AND b.check_in < $7::date
				AND b.check_out > $6::date
			)
		)
        ORDER BY created_at DESC, id DESC
        LIMIT $8 OFFSET $9
    `

	rows, err := r.sqlDB.QueryContext(
		ctx,
		query,
		filter.RoomTypeID,
		filter.MinPrice,
		filter.MaxPrice,
		filter.Search,
		filter.Status,
		filter.CheckIn,
		filter.CheckOut,
		filter.Limit,
		filter.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rooms := make([]model.Room, 0)

	for rows.Next() {
		var room model.Room

		if err := rows.Scan(
			&room.ID,
			&room.RoomTypeID,
			&room.RoomNumber,
			&room.Name,
			&room.Description,
			&room.PricePerNight,
			&room.Status,
			&room.CreatedAt,
			&room.UpdatedAt,
		); err != nil {
			return nil, err
		}

		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rooms, nil
}

func (r *RoomRepository) FindByID(ctx context.Context, id string) (*model.Room, error) {
	var room model.Room

	err := r.sqlDB.QueryRowContext(ctx, `select * FROM rooms where id = $1`, id).Scan(
		&room.ID,
		&room.RoomTypeID,
		&room.RoomNumber,
		&room.Name,
		&room.Description,
		&room.PricePerNight,
		&room.Status,
		&room.CreatedAt,
		&room.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &room, nil
}

func (r *RoomRepository) Create(ctx context.Context, room *model.Room) error {
	return r.db.WithContext(ctx).Create(room).Error
}

func (r *RoomRepository) Update(ctx context.Context, room *model.Room) error {
	result := r.db.WithContext(ctx).Model(&model.Room{}).
		Where("id = ?", room.ID).
		Updates(map[string]interface{}{
			"room_type_id":    room.RoomTypeID,
			"room_number":     room.RoomNumber,
			"name":            room.Name,
			"description":     room.Description,
			"price_per_night": room.PricePerNight,
			"status":          room.Status,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *RoomRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&model.Room{}, "id = ?", id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *RoomRepository) Count(ctx context.Context, filter RoomFilter) (int, error) {
	var total int

	err := r.sqlDB.QueryRowContext(ctx, `
        SELECT COUNT(*)
        FROM rooms
        WHERE ($1 = '' OR room_type_id = $1::uuid)
          AND ($2::numeric IS NULL OR price_per_night >= $2)
          AND ($3::numeric IS NULL OR price_per_night <= $3)
          AND (
              $4 = ''
              OR room_number ILIKE '%' || $4 || '%'
              OR name ILIKE '%' || $4 || '%'
          )
          AND ($5 = '' OR status = $5)
		  AND (
			$6::date IS NULL
			OR NOT EXISTS (
				SELECT 1
				FROM bookings b
				WHERE b.room_id = rooms.id
				AND b.status IN ('pending', 'confirmed')
				AND (
					b.status = 'confirmed'
					OR b.expires_at > NOW()
				)
				AND b.check_in < $7::date
				AND b.check_out > $6::date
			)
		)
    `,
		filter.RoomTypeID,
		filter.MinPrice,
		filter.MaxPrice,
		filter.Search,
		filter.Status,
		filter.CheckIn,
		filter.CheckOut,
	).Scan(&total)

	if err != nil {
		return 0, err
	}

	return total, nil
}

func (r *RoomRepository) CheckAvailability(ctx context.Context, id string, checkIn time.Time, checkOut time.Time) (bool, error) {
	var available bool

	err := r.sqlDB.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM bookings
            WHERE room_id = $1
              AND (
                  status = 'confirmed'
                  OR (
                      status = 'pending'
                      AND expires_at > NOW()
                  )
              )
              AND check_in < $3
              AND check_out > $2
        );
    `, id, checkIn, checkOut).Scan(&available)

	if err != nil {
		return false, err
	}

	return !available, nil
}
