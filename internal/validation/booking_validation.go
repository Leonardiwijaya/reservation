package validation

import (
	"errors"
	"net/url"
	"strconv"
)

var (
	ErrInvalidPage   = errors.New("page must be a positive integer")
	ErrInvalidLimit  = errors.New("limit must be between 1 and 100")
	ErrInvalidStatus = errors.New("invalid booking status")
)

type BookingListQuery struct {
	Page   int
	Limit  int
	Offset int
	Status string
}

func ParseBookingListQuery(values url.Values) (BookingListQuery, error) {
	page := 1
	if rawPage := values.Get("page"); rawPage != "" {
		var err error
		page, err = strconv.Atoi(rawPage)
		if err != nil || page < 1 {
			return BookingListQuery{}, ErrInvalidPage
		}
	}

	limit := 10
	if rawLimit := values.Get("limit"); rawLimit != "" {
		var err error
		limit, err = strconv.Atoi(rawLimit)
		if err != nil || limit < 1 || limit > 100 {
			return BookingListQuery{}, ErrInvalidLimit
		}
	}

	status := values.Get("status")
	if status != "" && !IsValidBookingStatus(status) {
		return BookingListQuery{}, ErrInvalidStatus
	}

	return BookingListQuery{
		Page:   page,
		Limit:  limit,
		Offset: (page - 1) * limit,
		Status: status,
	}, nil
}

func IsValidBookingStatus(status string) bool {
	switch status {
	case "pending", "confirmed", "cancelled":
		return true
	default:
		return false
	}
}
