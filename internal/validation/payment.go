package validation

type PaymentIDParam struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type PaymentListQuery struct {
	Page   int    `form:"page" binding:"omitempty,gte=1"`
	Limit  int    `form:"limit" binding:"omitempty,gte=1,lte=100"`
	Status string `form:"status" binding:"omitempty,oneof=pending paid failed expired refunded"`
}
