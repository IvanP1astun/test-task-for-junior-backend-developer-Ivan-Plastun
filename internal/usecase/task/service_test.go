package task

import (
	"context"
	"errors"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// fakeRepo keeps tasks in memory so the usecase layer can be tested without a database.
type fakeRepo struct {
	tasks  map[int64]*taskdomain.Task
	nextID int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{tasks: map[int64]*taskdomain.Task{}, nextID: 1}
}

func (r *fakeRepo) Create(_ context.Context, t *taskdomain.Task) (*taskdomain.Task, error) {
	copy := *t
	copy.ID = r.nextID
	r.nextID++
	r.tasks[copy.ID] = &copy
	result := copy
	return &result, nil
}

func (r *fakeRepo) GetByID(_ context.Context, id int64) (*taskdomain.Task, error) {
	t, ok := r.tasks[id]
	if !ok {
		return nil, taskdomain.ErrNotFound
	}
	result := *t
	return &result, nil
}

func (r *fakeRepo) Update(_ context.Context, t *taskdomain.Task) (*taskdomain.Task, error) {
	if _, ok := r.tasks[t.ID]; !ok {
		return nil, taskdomain.ErrNotFound
	}
	copy := *t
	r.tasks[t.ID] = &copy
	result := copy
	return &result, nil
}

func (r *fakeRepo) Delete(_ context.Context, id int64) error {
	if _, ok := r.tasks[id]; !ok {
		return taskdomain.ErrNotFound
	}
	delete(r.tasks, id)
	return nil
}

func (r *fakeRepo) List(_ context.Context) ([]taskdomain.Task, error) {
	result := make([]taskdomain.Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		result = append(result, *t)
	}
	return result, nil
}

var fixedNow = time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

func newTestService() (*Service, *fakeRepo) {
	repo := newFakeRepo()
	service := NewService(repo)
	service.now = func() time.Time { return fixedNow }
	return service, repo
}

func TestCreateAppliesDefaults(t *testing.T) {
	service, _ := newTestService()

	created, err := service.Create(context.Background(), CreateInput{Title: "  Купить молоко  "})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if created.Title != "Купить молоко" {
		t.Errorf("title must be trimmed, got %q", created.Title)
	}
	if created.Status != taskdomain.StatusNew {
		t.Errorf("default status must be new, got %q", created.Status)
	}
	if !created.ScheduledAt.Equal(fixedNow) {
		t.Errorf("scheduled_at must default to now, got %v", created.ScheduledAt)
	}
	if !created.CreatedAt.Equal(fixedNow) || !created.UpdatedAt.Equal(fixedNow) {
		t.Errorf("created_at/updated_at must use the service clock")
	}
}

func TestCreateKeepsScheduledAtAndRecurrence(t *testing.T) {
	service, _ := newTestService()
	when := time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC)

	created, err := service.Create(context.Background(), CreateInput{
		Title:       "Планёрка",
		ScheduledAt: when,
		Recurrence:  &RecurrenceInput{Type: taskdomain.RecurrenceDaily, Interval: 2},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !created.ScheduledAt.Equal(when) {
		t.Errorf("scheduled_at was not saved: %v", created.ScheduledAt)
	}
	if created.Recurrence == nil || created.Recurrence.Type != taskdomain.RecurrenceDaily || created.Recurrence.Interval != 2 {
		t.Errorf("recurrence was lost: %+v", created.Recurrence)
	}
}

func TestCreateValidation(t *testing.T) {
	service, _ := newTestService()
	dates := []time.Time{fixedNow}

	cases := map[string]CreateInput{
		"empty title":            {Title: "   "},
		"unknown status":         {Title: "x", Status: "frozen"},
		"daily without interval": {Title: "x", Recurrence: &RecurrenceInput{Type: taskdomain.RecurrenceDaily}},
		"monthly day too big":    {Title: "x", Recurrence: &RecurrenceInput{Type: taskdomain.RecurrenceMonthly, DayOfMonth: 32}},
		"monthly day zero":       {Title: "x", Recurrence: &RecurrenceInput{Type: taskdomain.RecurrenceMonthly}},
		"dates without dates":    {Title: "x", Recurrence: &RecurrenceInput{Type: taskdomain.RecurrenceDates}},
		"parity wrong":           {Title: "x", Recurrence: &RecurrenceInput{Type: taskdomain.RecurrenceParity, Parity: "third"}},
		"unknown recurrence":     {Title: "x", Recurrence: &RecurrenceInput{Type: "yearly"}},
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := service.Create(context.Background(), input); !errors.Is(err, ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}
		})
	}

	valid := []RecurrenceInput{
		{Type: taskdomain.RecurrenceDaily, Interval: 1},
		{Type: taskdomain.RecurrenceMonthly, DayOfMonth: 31},
		{Type: taskdomain.RecurrenceDates, SpecificDates: dates},
		{Type: taskdomain.RecurrenceParity, Parity: "even"},
		{Type: taskdomain.RecurrenceParity, Parity: "odd"},
	}
	for _, recurrence := range valid {
		recurrence := recurrence
		if _, err := service.Create(context.Background(), CreateInput{Title: "ok", Recurrence: &recurrence}); err != nil {
			t.Errorf("recurrence %q must be valid: %v", recurrence.Type, err)
		}
	}
}

func TestUpdateKeepsScheduledAtWhenNotProvided(t *testing.T) {
	service, _ := newTestService()
	when := time.Date(2026, 7, 7, 7, 0, 0, 0, time.UTC)
	created, _ := service.Create(context.Background(), CreateInput{Title: "a", ScheduledAt: when})

	updated, err := service.Update(context.Background(), created.ID, UpdateInput{Title: "b", Status: taskdomain.StatusDone})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !updated.ScheduledAt.Equal(when) {
		t.Errorf("PUT without scheduled_at must keep %v, got %v", when, updated.ScheduledAt)
	}
	if updated.Title != "b" || updated.Status != taskdomain.StatusDone {
		t.Errorf("fields were not updated: %+v", updated)
	}
}

func TestUpdateSavesRecurrenceAndValidatesIt(t *testing.T) {
	service, _ := newTestService()
	created, _ := service.Create(context.Background(), CreateInput{Title: "a"})

	updated, err := service.Update(context.Background(), created.ID, UpdateInput{
		Title:      "a",
		Status:     taskdomain.StatusInProgress,
		Recurrence: &RecurrenceInput{Type: taskdomain.RecurrenceParity, Parity: "odd"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Recurrence == nil || updated.Recurrence.Parity != "odd" {
		t.Errorf("recurrence was lost on update: %+v", updated.Recurrence)
	}

	_, err = service.Update(context.Background(), created.ID, UpdateInput{
		Title:      "a",
		Status:     taskdomain.StatusNew,
		Recurrence: &RecurrenceInput{Type: "yearly"},
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("invalid recurrence on update must fail, got %v", err)
	}
}

func TestUpdateAndDeleteNotFound(t *testing.T) {
	service, _ := newTestService()

	_, err := service.Update(context.Background(), 42, UpdateInput{Title: "x", Status: taskdomain.StatusNew})
	if !errors.Is(err, taskdomain.ErrNotFound) {
		t.Errorf("update of a missing task must return ErrNotFound, got %v", err)
	}
	if err := service.Delete(context.Background(), 42); !errors.Is(err, taskdomain.ErrNotFound) {
		t.Errorf("delete of a missing task must return ErrNotFound, got %v", err)
	}
}

func TestNonPositiveIDIsRejected(t *testing.T) {
	service, _ := newTestService()

	if _, err := service.GetByID(context.Background(), 0); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("GetByID(0): %v", err)
	}
	if _, err := service.Update(context.Background(), -1, UpdateInput{Title: "x", Status: taskdomain.StatusNew}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("Update(-1): %v", err)
	}
	if err := service.Delete(context.Background(), 0); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("Delete(0): %v", err)
	}
}

func TestListReturnsAllTasks(t *testing.T) {
	service, _ := newTestService()
	for _, title := range []string{"a", "b", "c"} {
		if _, err := service.Create(context.Background(), CreateInput{Title: title}); err != nil {
			t.Fatal(err)
		}
	}

	tasks, err := service.List(context.Background())
	if err != nil || len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d (%v)", len(tasks), err)
	}
}
