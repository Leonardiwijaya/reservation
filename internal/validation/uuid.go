package validation

import (
	"strings"

	"github.com/google/uuid"
)

func IsValidUUID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed.String() == strings.ToLower(id)
}
