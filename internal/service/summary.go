package service

import (
	"errors"
)

// ParseSummary validates that newSummary is non-empty and returns it.
func ParseSummary(newSummary string) (string, error) {
	if len(newSummary) < 1 {
		return "", errors.New("summary empty")
	}
	return newSummary, nil
}
