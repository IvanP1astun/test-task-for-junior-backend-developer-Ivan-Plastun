package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := s.validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledAt: normalized.ScheduledAt,
		Recurrence:  toRecurrence(normalized.Recurrence),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	// PUT without scheduled_at keeps the current time instead of resetting it to the zero date.
	if normalized.ScheduledAt.IsZero() {
		current, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		normalized.ScheduledAt = current.ScheduledAt
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledAt: normalized.ScheduledAt,
		Recurrence:  toRecurrence(normalized.Recurrence),
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.ScheduledAt.IsZero() {
		input.ScheduledAt = s.now()
	}

	if input.Recurrence != nil {
		if err := validateRecurrence(input.Recurrence); err != nil {
			return CreateInput{}, err
		}
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		if err := validateRecurrence(input.Recurrence); err != nil {
			return UpdateInput{}, err
		}
	}

	return input, nil
}

func validateRecurrence(r *RecurrenceInput) error {
	switch r.Type {
	case taskdomain.RecurrenceDaily:
		if r.Interval <= 0 {
			return fmt.Errorf("%w: interval must be > 0 for daily tasks", ErrInvalidInput)
		}
	case taskdomain.RecurrenceMonthly:
		if r.DayOfMonth < 1 || r.DayOfMonth > 31 {
			return fmt.Errorf("%w: day_of_month must be between 1 and 31", ErrInvalidInput)
		}
	case taskdomain.RecurrenceDates:
		if len(r.SpecificDates) == 0 {
			return fmt.Errorf("%w: specific_dates cannot be empty", ErrInvalidInput)
		}
	case taskdomain.RecurrenceParity:
		if r.Parity != "even" && r.Parity != "odd" {
			return fmt.Errorf("%w: parity must be 'even' or 'odd'", ErrInvalidInput)
		}
	default:
		return fmt.Errorf("%w: unknown recurrence type", ErrInvalidInput)
	}
	return nil
}

func toRecurrence(r *RecurrenceInput) *taskdomain.Recurrence {
	if r == nil {
		return nil
	}

	return &taskdomain.Recurrence{
		Type:          r.Type,
		Interval:      r.Interval,
		DayOfMonth:    r.DayOfMonth,
		SpecificDates: r.SpecificDates,
		Parity:        r.Parity,
	}
}
