package validation

import (
	"errors"
	"time"
)

var (
	ErrInvalidPage   = errors.New("page must be a positive integer")
	ErrInvalidLimit  = errors.New("limit must be between 1 and 100")
	ErrInvalidStatus = errors.New("invalid booking status")
)

type BookingListQuery struct {
	Page   int    `form:"page,default=1" binding:"gte=1"`
	Limit  int    `form:"limit,default=10" binding:"gte=1,lte=100"`
	Status string `form:"status" binding:"omitempty,oneof=pending confirmed cancelled"`
}

type BookingIDParam struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type StoreBookingRequest struct {
	RoomID   string    `json:"room_id" binding:"required,uuid"`
	CheckIn  time.Time `json:"check_in" binding:"required" time_format:"2006-01-02"`
	CheckOut time.Time `json:"check_out" binding:"required" time_format:"2006-01-02"`
}

type UpdateBookingRequest struct {
	RoomID   string    `json:"room_id" binding:"required,uuid"`
	CheckIn  time.Time `json:"check_in" binding:"required" time_format:"2006-01-02"`
	CheckOut time.Time `json:"check_out" binding:"required" time_format:"2006-01-02"`
}

type UpdateBookingStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=confirmed cancelled completed"`
}

// func ParseBookingListQuery(values url.Values) (BookingListQuery, error) {
// 	page := 1
// 	if rawPage := values.Get("page"); rawPage != "" {
// 		var err error
// 		page, err = strconv.Atoi(rawPage)
// 		if err != nil || page < 1 {
// 			return BookingListQuery{}, ErrInvalidPage
// 		}
// 	}

// 	limit := 10
// 	if rawLimit := values.Get("limit"); rawLimit != "" {
// 		var err error
// 		limit, err = strconv.Atoi(rawLimit)
// 		if err != nil || limit < 1 || limit > 100 {
// 			return BookingListQuery{}, ErrInvalidLimit
// 		}
// 	}

// 	status := values.Get("status")
// 	if status != "" && !IsValidBookingStatus(status) {
// 		return BookingListQuery{}, ErrInvalidStatus
// 	}

// 	return BookingListQuery{
// 		Page:   page,
// 		Limit:  limit,
// 		Offset: (page - 1) * limit,
// 		Status: status,
// 	}, nil
// }

// func IsValidBookingStatus(status string) bool {
// 	switch status {
// 	case "pending", "confirmed", "cancelled":
// 		return true
// 	default:
// 		return false
// 	}
// }
