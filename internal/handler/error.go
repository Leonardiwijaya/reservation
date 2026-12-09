package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"reservation/internal/middleware"
	"reservation/internal/response"
	"reservation/internal/service"

	"github.com/gin-gonic/gin"
)

func handleServiceError(
	c *gin.Context,
	err error,
	operation string,
	notFoundMessage string,
) {
	if errors.Is(err, service.ErrConflict) {
		response.Error(c, http.StatusConflict, err.Error())
		return
	}

	if errors.Is(err, service.ErrInvalidInput) {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if errors.Is(err, service.ErrInvalidRefreshToken) {
		response.Error(c, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	if errors.Is(err, sql.ErrNoRows) {
		response.Error(c, http.StatusNotFound, notFoundMessage)
		return
	}

	middleware.FromContext(c).Error(
		operation,
		"error", err,
	)

	response.Error(
		c,
		http.StatusInternalServerError,
		"internal server error",
	)
}
