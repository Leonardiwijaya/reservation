package middleware

import (
	"fmt"
	"net/http"
	"reservation/internal/validation"

	"github.com/gin-gonic/gin"
)

const validatedRequestKey = "validatedRequest"

func requestKey[T any]() string {
	var req T
	return fmt.Sprintf("%s:%T", validatedRequestKey, &req)
}

func ValidateJSON[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req T

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Request validation failed",
				"errors":  validation.FormatErrors(err),
			})
			c.Abort()
			return
		}

		c.Set(requestKey[T](), &req)
		c.Next()
	}
}

func ValidateQuery[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req T

		if err := c.ShouldBindQuery(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Request validation failed",
				"errors": validation.FormatQueryErrors[T](
					err,
					c.Request.URL.Query(),
				),
			})
			c.Abort()
			return
		}

		c.Set(requestKey[T](), &req)
		c.Next()
	}
}

func ValidateURI[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req T

		if err := c.ShouldBindUri(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Request validation failed",
				"errors":  validation.FormatErrors(err),
			})
			c.Abort()
			return
		}

		c.Set(requestKey[T](), &req)
		c.Next()
	}
}

func GetValidatedRequest[T any](c *gin.Context) (*T, bool) {
	value, exists := c.Get(requestKey[T]())
	if !exists {
		return nil, false
	}

	req, ok := value.(*T)
	return req, ok
}
