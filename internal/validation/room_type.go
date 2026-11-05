package validation

type RoomTypeListQuery struct {
	Page  int `form:"page,default=1" binding:"gte=1"`
	Limit int `form:"limit,default=10" binding:"gte=1,lte=100"`
}

type RoomTypeIDParam struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type StoreRoomTypeRequest struct {
	Name        string  `json:"name" binding:"required,min=3,max=100"`
	Description *string `json:"description"`
}

type UpdateRoomTypeRequest struct {
	Name        string  `json:"name" binding:"required,min=3,max=100"`
	Description *string `json:"description"`
}
