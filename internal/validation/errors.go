package validation

import (
	"errors"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

func FormatQueryErrors[T any](err error, query url.Values) map[string]string {
	fields := FormatErrors(err)

	var timeErr *time.ParseError
	if errors.As(err, &timeErr) {
		fields = make(map[string]string)

		var req T
		reqType := reflect.TypeOf(req)

		for i := 0; i < reqType.NumField(); i++ {
			field := reqType.Field(i)

			if field.Type != reflect.TypeOf(time.Time{}) {
				continue
			}

			name := strings.Split(field.Tag.Get("form"), ",")[0]
			if name == "" {
				continue
			}

			value := query.Get(name)
			if value == "" {
				continue
			}

			layout := field.Tag.Get("time_format")
			if layout == "" {
				layout = time.RFC3339
			}

			if _, parseErr := time.Parse(layout, value); parseErr != nil {
				fields[name] = "Invalid date format"
			}
		}

		return fields
	}

	var numErr *strconv.NumError
	if !errors.As(err, &numErr) {
		return fields
	}

	fields = make(map[string]string)

	var req T
	reqType := reflect.TypeOf(req)

	for i := 0; i < reqType.NumField(); i++ {
		field := reqType.Field(i)

		if field.Type.Kind() != reflect.Int {
			continue
		}

		name := strings.Split(field.Tag.Get("form"), ",")[0]
		if name == "" {
			continue
		}

		value := query.Get(name)
		if value == "" {
			continue
		}

		if _, parseErr := strconv.Atoi(value); parseErr != nil {
			fields[name] = "Must be a number"
		}
	}

	return fields
}
