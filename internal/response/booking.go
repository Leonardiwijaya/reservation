package response

import "time"

type BookingDetail struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Status    string    `json:"status"`
	CheckIn   time.Time `json:"check_in"`
	CheckOut  time.Time `json:"check_out"`
	CreatedAt time.Time `json:"created_at"`

	Room RoomDetail `json:"room"`
}

type RoomDetail struct {
	ID            string         `json:"id"`
	RoomNumber    string         `json:"room_number"`
	Name          *string        `json:"name"`
	PricePerNight float64        `json:"price_per_night"`
	RoomType      RoomTypeDetail `json:"room_type"`
}

type RoomTypeDetail struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
