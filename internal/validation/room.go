package validation

import (
	"time"

	"github.com/go-playground/validator/v10"
)

type RoomListQuery struct {
	Page       int        `form:"page,default=1" binding:"gte=1"`
	Limit      int        `form:"limit,default=10" binding:"gte=1,lte=100"`
	RoomTypeID string     `form:"room_type_id"`
	MinPrice   *float64   `form:"min_price" binding:"omitempty,gte=0"`
	MaxPrice   *float64   `form:"max_price" binding:"omitempty,gte=0"`
	Search     string     `form:"search" binding:"omitempty,max=100"`
	Status     string     `form:"status" binding:"omitempty,oneof=available maintenance inactive"`
	CheckIn    *time.Time `form:"check_in" time_format:"2006-01-02" binding:"required_with=CheckOut,room_date_range"`
	CheckOut   *time.Time `form:"check_out" time_format:"2006-01-02" binding:"required_with=CheckIn"`
}

type RoomIDParam struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type StoreRoomRequest struct {
	RoomTypeID    string  `json:"room_type_id" binding:"required,uuid"`
	RoomNumber    string  `json:"room_number" binding:"required,max=20"`
	Name          *string `json:"name" binding:"omitempty,max=100"`
	Description   *string `json:"description"`
	PricePerNight float64 `json:"price_per_night" binding:"required,gte=0,lte=9999999999.99"`
	Status        string  `json:"status" binding:"omitempty,oneof=available maintenance inactive"`
}

type UpdateRoomRequest struct {
	RoomTypeID    string  `json:"room_type_id" binding:"required,uuid"`
	RoomNumber    string  `json:"room_number" binding:"required,max=20"`
	Name          *string `json:"name" binding:"omitempty,max=100"`
	Description   *string `json:"description"`
	PricePerNight float64 `json:"price_per_night" binding:"required,gte=0,lte=9999999999.99"`
	Status        string  `json:"status" binding:"required,oneof=available maintenance inactive"`
}

type RoomAvailabilityQuery struct {
	CheckIn  time.Time `form:"check_in" binding:"required" time_format:"2006-01-02"`
	CheckOut time.Time `form:"check_out" binding:"required" time_format:"2006-01-02"`
}

func validateRoomDateRange(fl validator.FieldLevel) bool {
	req := fl.Parent().Interface().(RoomListQuery)

	if req.CheckIn == nil || req.CheckOut == nil {
		return true
	}

	return req.CheckOut.After(*req.CheckIn)
}
