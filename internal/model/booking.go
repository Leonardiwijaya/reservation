package model

import "time"

type Booking struct {
	ID        string    `gorm:"type:uuid;default:uuidv7();primaryKey" json:"id"`
	RoomID    string    `gorm:"type:uuid;not null" json:"room_id"`
	UserID    string    `gorm:"type:uuid;not null" json:"user_id"`
	CheckIn   time.Time `gorm:"type:date;not null" json:"check_in"`
	CheckOut  time.Time `gorm:"type:date;not null" json:"check_out"`
	Status    string    `gorm:"type:varchar(20);not null" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
