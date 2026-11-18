package validation

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"reflect"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func FormatErrors(err error) map[string]string {
	fields := make(map[string]string)

	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		for _, fieldErr := range validationErrors {
			field := strings.ToLower(fieldErr.Field())

			switch fieldErr.Tag() {
			case "required":
				fields[field] = "Required"
			case "min":
				fields[field] = fmt.Sprintf("Minimum %s", fieldErr.Param())
			case "max":
				fields[field] = fmt.Sprintf("Maximum %s", fieldErr.Param())
			case "gte":
				fields[field] = fmt.Sprintf("Minimum value %s", fieldErr.Param())
			case "lte":
				fields[field] = fmt.Sprintf("Maximum value %s", fieldErr.Param())
			case "uuid":
				fields[field] = "Invalid UUID format"
			default:
				fields[field] = "Invalid value"
			}
		}
		return fields
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		field := typeErr.Field
		if field == "" {
			field = "body"
		}

		fields[field] = fmt.Sprintf("Invalid data type, must be %s", typeErr.Type)
		return fields
	}

	fields["body"] = "Invalid request format"
	return fields
}

func RegisterFieldNames() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		if err := v.RegisterValidation("room_date_range", validateRoomDateRange); err != nil {
			panic(err)
		}

		v.RegisterTagNameFunc(func(field reflect.StructField) string {
			name := strings.SplitN(field.Tag.Get("form"), ",", 2)[0]

			if name == "" {
				name = strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
			}

			if name == "" {
				name = strings.SplitN(field.Tag.Get("uri"), ",", 2)[0]
			}

			return name
		})
	}
}
