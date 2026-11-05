package handler

import (
	"net/http"
	"reservation/internal/middleware"
	"reservation/internal/response"

	"github.com/gin-gonic/gin"
)

func getValidatedRequest[T any](c *gin.Context) (*T, bool) {
	req, ok := middleware.GetValidatedRequest[T](c)
	if !ok {
		response.Error(c, http.StatusInternalServerError, "internal server error")
		return nil, false
	}

	return req, true
}
