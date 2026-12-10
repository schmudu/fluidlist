package service

import (
	"errors"
	"strings"
)

// ParseSummary validates that newSummary is non-empty and a single line, and returns it.
func ParseSummary(newSummary string) (string, error) {
	if len(newSummary) < 1 {
		return "", errors.New("summary empty")
	}
	if err := validateSummaryIsSingleLine(newSummary); err != nil {
		return "", err
	}
	return newSummary, nil
}

// validateSummaryIsSingleLine rejects summaries containing line breaks, because an
// item file stores the summary on one line and only that line is read back.
func validateSummaryIsSingleLine(summary string) error {
	if strings.ContainsAny(summary, "\r\n") {
		return errors.New("summary must be a single line")
	}
	return nil
}
