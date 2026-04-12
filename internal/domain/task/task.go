package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

const (
    RecurrenceDaily    = "daily"
    RecurrenceMonthly  = "monthly"
    RecurrenceDates    = "specific_dates"
    RecurrenceParity   = "parity"
)

type Recurrence struct {
    Type          string      `json:"type"`
    Interval      int         `json:"interval"`
    DayOfMonth    int         `json:"day_of_month"`
    SpecificDates []time.Time `json:"specific_dates"`
    Parity        string      `json:"parity"`
}

type Task struct {
	ID          int64     `json:"id"`
	ParentID    *int64     `json:"parent_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	ScheduledAt time.Time  `json:"scheduled_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Recurrence  *Recurrence `json:"recurrence,omitempty"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
