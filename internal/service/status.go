package service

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
