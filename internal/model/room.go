package model

import "time"

type Room struct {
	ID            string    `gorm:"type:uuid;default:uuidv7();primaryKey" json:"id"`
	RoomTypeID    string    `gorm:"type:uuid;not null" json:"room_type_id"`
	RoomNumber    string    `gorm:"type:varchar(20);not null;unique" json:"room_number"`
	Name          *string   `gorm:"type:varchar(100)" json:"name"`
	Description   *string   `gorm:"type:text" json:"description"`
	PricePerNight float64   `gorm:"type:numeric(12,2);not null" json:"price_per_night"`
	Status        string    `gorm:"type:varchar(20);not null;default:available" json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
