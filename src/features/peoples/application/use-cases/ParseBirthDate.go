package usecases

import (
	"fmt"
	"time"
)

func parseBirthDate(value *string) (*time.Time, error) {
	if value == nil || *value == "" {
		return nil, nil
	}

	birthDate, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", ErrInvalidBirthDate, *value)
	}

	return &birthDate, nil
}
