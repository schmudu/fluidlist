package service

import (
	"fmt"
	"strings"
)

type Status int

const (
	StatusTodo Status = iota
	StatusInProgress
	StatusDone
)

// IsValid returns the bool to represent whether status is a valid entry
func (s Status) IsValid() bool {
	switch s {
	case StatusTodo:
		return true
	case StatusInProgress:
		return true
	case StatusDone:
		return true
	default:
		return false
	}
}

// Status returns the numeric string code representing s.
func (s Status) Status() string {
	switch s {
	case StatusTodo:
		return "0"
	case StatusInProgress:
		return "1"
	case StatusDone:
		return "2"
	default:
		return "3"
	}
}

// ToString returns the human-readable label for s.
func (s Status) ToString() string {
	switch s {
	case StatusTodo:
		return "todo"
	case StatusInProgress:
		return "in progress"
	case StatusDone:
		return "done"
	default:
		return "unknown"
	}
}

// ParseStatus parses a status string into its corresponding Status value.
func ParseStatus(status string) (Status, error) {
	switch strings.ToLower(status) {
	case "todo":
		return StatusTodo, nil
	case "in progress":
		return StatusInProgress, nil
	case "in-progress":
		return StatusInProgress, nil
	case "progress":
		return StatusInProgress, nil
	case "done":
		return StatusDone, nil
	}
	return StatusTodo, fmt.Errorf("invalid status - %s. Valid options: todo, in-progress, done", status)
}
