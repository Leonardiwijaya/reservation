package validation

import (
	"errors"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

func FormatQueryErrors[T any](err error, query url.Values) map[string]string {
	fields := FormatErrors(err)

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
