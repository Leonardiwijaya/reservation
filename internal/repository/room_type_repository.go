package repository

import (
	"context"
	"database/sql"
	"reservation/internal/model"

	"gorm.io/gorm"
)

type RoomTypeRepository struct {
	db    *gorm.DB
	sqlDB *sql.DB
}

type RoomTypeFilter struct {
	Page   int
	Limit  int
	Offset int
}

func NewRoomTypeRepository(db *gorm.DB) *RoomTypeRepository {
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	return &RoomTypeRepository{
		db:    db,
		sqlDB: sqlDB,
	}
}

func (r *RoomTypeRepository) FindAll(ctx context.Context, filter RoomTypeFilter) ([]model.RoomType, error) {
	query := `select * FROM room_types
	ORDER BY created_at desc, id desc
	LIMIT $1 OFFSET $2`

	rows, err := r.sqlDB.QueryContext(ctx, query, filter.Limit, filter.Offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	roomTypes := make([]model.RoomType, 0)

	for rows.Next() {
		var roomType model.RoomType

		if err := rows.Scan(
			&roomType.ID,
			&roomType.Name,
			&roomType.Description,
			&roomType.CreatedAt,
			&roomType.UpdatedAt,
		); err != nil {
			return nil, err
		}

		roomTypes = append(roomTypes, roomType)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return roomTypes, nil
}

func (r *RoomTypeRepository) FindByID(ctx context.Context, id string) (*model.RoomType, error) {
	var roomType model.RoomType

	err := r.sqlDB.QueryRowContext(ctx, `select * FROM room_types where id = $1`, id).Scan(
		&roomType.ID,
		&roomType.Name,
		&roomType.Description,
		&roomType.CreatedAt,
		&roomType.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &roomType, nil
}

func (r *RoomTypeRepository) Create(ctx context.Context, room_types *model.RoomType) error {
	return r.db.WithContext(ctx).Create(room_types).Error
}

func (r *RoomTypeRepository) Update(ctx context.Context, room_types *model.RoomType) error {
	result := r.db.WithContext(ctx).Model(&model.RoomType{}).
		Where("id = ?", room_types.ID).
		Updates(map[string]interface{}{
			"name":        room_types.Name,
			"description": room_types.Description,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *RoomTypeRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&model.RoomType{}, "id = ?", id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *RoomTypeRepository) Count(ctx context.Context) (int, error) {
	var total int

	err := r.sqlDB.QueryRowContext(ctx, `
        SELECT COUNT(*)
        FROM room_types`).Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}
