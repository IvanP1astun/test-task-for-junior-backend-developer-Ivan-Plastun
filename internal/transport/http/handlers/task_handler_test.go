package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

// stubUsecase records what the handler passes down and returns a prepared result.
type stubUsecase struct {
	created    taskusecase.CreateInput
	updated    taskusecase.UpdateInput
	updatedID  int64
	result     *taskdomain.Task
	err        error
	createCall int
}

func (s *stubUsecase) Create(_ context.Context, in taskusecase.CreateInput) (*taskdomain.Task, error) {
	s.createCall++
	s.created = in
	return s.result, s.err
}

func (s *stubUsecase) GetByID(_ context.Context, _ int64) (*taskdomain.Task, error) {
	return s.result, s.err
}

func (s *stubUsecase) Update(_ context.Context, id int64, in taskusecase.UpdateInput) (*taskdomain.Task, error) {
	s.updatedID = id
	s.updated = in
	return s.result, s.err
}

func (s *stubUsecase) Delete(_ context.Context, _ int64) error { return s.err }

func (s *stubUsecase) List(_ context.Context) ([]taskdomain.Task, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []taskdomain.Task{*s.result}, nil
}

func newRequest(method, body string, vars map[string]string) *http.Request {
	request := httptest.NewRequest(method, "/api/v1/tasks", strings.NewReader(body))
	if vars != nil {
		request = mux.SetURLVars(request, vars)
	}
	return request
}

func sampleTask() *taskdomain.Task {
	return &taskdomain.Task{ID: 7, Title: "t", Status: taskdomain.StatusNew, ScheduledAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
}

func TestCreatePassesRecurrenceToUsecase(t *testing.T) {
	uc := &stubUsecase{result: sampleTask()}
	handler := NewTaskHandler(uc)
	body := `{"title":"t","scheduled_at":"2026-03-01T10:00:00Z","recurrence":{"type":"daily","interval":3}}`

	recorder := httptest.NewRecorder()
	handler.Create(recorder, newRequest(http.MethodPost, body, nil))

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if uc.created.Recurrence == nil || uc.created.Recurrence.Type != "daily" || uc.created.Recurrence.Interval != 3 {
		t.Errorf("recurrence did not reach the usecase: %+v", uc.created.Recurrence)
	}
	if uc.created.ScheduledAt.IsZero() {
		t.Errorf("scheduled_at did not reach the usecase")
	}
}

func TestCreateWithoutRecurrenceSendsNil(t *testing.T) {
	uc := &stubUsecase{result: sampleTask()}
	handler := NewTaskHandler(uc)

	recorder := httptest.NewRecorder()
	handler.Create(recorder, newRequest(http.MethodPost, `{"title":"t"}`, nil))

	if recorder.Code != http.StatusCreated || uc.created.Recurrence != nil {
		t.Errorf("code=%d recurrence=%+v", recorder.Code, uc.created.Recurrence)
	}
}

func TestCreateRejectsBrokenAndUnknownJSON(t *testing.T) {
	for name, body := range map[string]string{
		"broken JSON":   `{"title":`,
		"unknown field": `{"title":"t","colour":"red"}`,
	} {
		t.Run(name, func(t *testing.T) {
			uc := &stubUsecase{result: sampleTask()}
			recorder := httptest.NewRecorder()
			NewTaskHandler(uc).Create(recorder, newRequest(http.MethodPost, body, nil))

			if recorder.Code != http.StatusBadRequest || uc.createCall != 0 {
				t.Errorf("expected 400 without calling the usecase, got %d (calls=%d)", recorder.Code, uc.createCall)
			}
		})
	}
}

func TestUsecaseErrorsBecomeHTTPStatuses(t *testing.T) {
	cases := map[string]struct {
		err  error
		want int
	}{
		"invalid input": {taskusecase.ErrInvalidInput, http.StatusBadRequest},
		"not found":     {taskdomain.ErrNotFound, http.StatusNotFound},
		"other":         {context.DeadlineExceeded, http.StatusInternalServerError},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			NewTaskHandler(&stubUsecase{err: tc.err}).Create(recorder, newRequest(http.MethodPost, `{"title":"t"}`, nil))

			if recorder.Code != tc.want {
				t.Errorf("expected %d, got %d", tc.want, recorder.Code)
			}
		})
	}
}

func TestUpdatePassesIDAndRecurrence(t *testing.T) {
	uc := &stubUsecase{result: sampleTask()}
	body := `{"title":"t","status":"done","recurrence":{"type":"parity","parity":"even"}}`

	recorder := httptest.NewRecorder()
	NewTaskHandler(uc).Update(recorder, newRequest(http.MethodPut, body, map[string]string{"id": "7"}))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if uc.updatedID != 7 || uc.updated.Recurrence == nil || uc.updated.Recurrence.Parity != "even" {
		t.Errorf("id=%d recurrence=%+v", uc.updatedID, uc.updated.Recurrence)
	}
}

func TestGetByIDRejectsBadID(t *testing.T) {
	for _, id := range []string{"abc", "0", "-5"} {
		recorder := httptest.NewRecorder()
		NewTaskHandler(&stubUsecase{result: sampleTask()}).GetByID(recorder, newRequest(http.MethodGet, "", map[string]string{"id": id}))

		if recorder.Code != http.StatusBadRequest {
			t.Errorf("id %q: expected 400, got %d", id, recorder.Code)
		}
	}
}

func TestListReturnsJSONArrayWithRecurrence(t *testing.T) {
	task := sampleTask()
	task.Recurrence = &taskdomain.Recurrence{Type: taskdomain.RecurrenceMonthly, DayOfMonth: 15}

	recorder := httptest.NewRecorder()
	NewTaskHandler(&stubUsecase{result: task}).List(recorder, newRequest(http.MethodGet, "", nil))

	var response []taskDTO
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if recorder.Code != http.StatusOK || len(response) != 1 || response[0].Recurrence == nil || response[0].Recurrence.DayOfMonth != 15 {
		t.Errorf("code=%d response=%+v", recorder.Code, response)
	}
}
