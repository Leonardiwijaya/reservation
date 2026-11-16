package model

import "time"

const (
	BookingStatusPending   = "pending"
	BookingStatusConfirmed = "confirmed"
	BookingStatusCancelled = "cancelled"
	BookingStatusCompleted = "completed"
)

type Booking struct {
	ID        string     `gorm:"type:uuid;default:uuidv7();primaryKey" json:"id"`
	RoomID    string     `gorm:"type:uuid;not null" json:"room_id"`
	UserID    string     `gorm:"type:uuid;not null" json:"user_id"`
	CheckIn   time.Time  `gorm:"type:date;not null" json:"check_in"`
	CheckOut  time.Time  `gorm:"type:date;not null" json:"check_out"`
	Status    string     `gorm:"type:varchar(20);not null;default:pending" json:"status"`
	ExpiresAt *time.Time `gorm:"type:timestamptz" json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func CanTransitionBookingStatus(currentStatus, newStatus string) bool {
	switch currentStatus {
	case BookingStatusPending:
		return newStatus == BookingStatusConfirmed ||
			newStatus == BookingStatusCancelled

	case BookingStatusConfirmed:
		return newStatus == BookingStatusCancelled ||
			newStatus == BookingStatusCompleted
	}

	return false
}
