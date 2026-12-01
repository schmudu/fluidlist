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
	return StatusTodo, fmt.Errorf("invalid status - %s", status)
}
