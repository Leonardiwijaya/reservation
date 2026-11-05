package validation

type RoomListQuery struct {
	Page  int `form:"page,default=1" binding:"gte=1"`
	Limit int `form:"limit,default=10" binding:"gte=1,lte=100"`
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
