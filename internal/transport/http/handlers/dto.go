package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type recurrenceDTO struct {
	Type          string      `json:"type"`
	Interval      int         `json:"interval,omitempty"`
	DayOfMonth    int         `json:"day_of_month,omitempty"`
	SpecificDates []time.Time `json:"specific_dates,omitempty"`
	Parity        string      `json:"parity,omitempty"`
}

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt time.Time         `json:"scheduled_at"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt time.Time         `json:"scheduled_at"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	dto := taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		ScheduledAt: task.ScheduledAt,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	if task.Recurrence != nil {
		dto.Recurrence = &recurrenceDTO{
			Type:          task.Recurrence.Type,
			Interval:      task.Recurrence.Interval,
			DayOfMonth:    task.Recurrence.DayOfMonth,
			SpecificDates: task.Recurrence.SpecificDates,
			Parity:        task.Recurrence.Parity,
		}
	}

	return dto
}

// toInput converts the request body into the usecase input.
func (d *recurrenceDTO) toInput() *taskusecase.RecurrenceInput {
	if d == nil {
		return nil
	}

	return &taskusecase.RecurrenceInput{
		Type:          d.Type,
		Interval:      d.Interval,
		DayOfMonth:    d.DayOfMonth,
		SpecificDates: d.SpecificDates,
		Parity:        d.Parity,
	}
}
