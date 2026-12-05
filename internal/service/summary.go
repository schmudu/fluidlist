package service

import (
	"errors"
	"fmt"
)

// ParseSummary validates that newSummary is non-empty and returns it.
func ParseSummary(newSummary string) (string, error) {
	fmt.Printf("length: %d", len(newSummary))
	if len(newSummary) < 1 {
		return "", errors.New("summary empty")
	}
	return newSummary, nil
}
