package helper

import (
	"strings"

	"github.com/google/uuid"
)

func ParseIDFromPath(path, prefix, suffix string) (uuid.UUID, bool) {
	if !strings.HasPrefix(path, prefix) {
		return uuid.Nil, false
	}

	value := strings.TrimPrefix(path, prefix)

	if suffix != "" {
		if !strings.HasSuffix(value, suffix) {
			return uuid.Nil, false
		}

		value = strings.TrimSuffix(value, suffix)
	}

	value = strings.Trim(value, "/")

	if value == "" || strings.Contains(value, "/") {
		return uuid.Nil, false
	}

	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, false
	}

	return id, true
}
