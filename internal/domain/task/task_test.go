package task

import "testing"

func TestStatusValid(t *testing.T) {
	for _, status := range []Status{StatusNew, StatusInProgress, StatusDone} {
		if !status.Valid() {
			t.Errorf("%q must be valid", status)
		}
	}
	for _, status := range []Status{"", "NEW", "archived"} {
		if status.Valid() {
			t.Errorf("%q must be invalid", status)
		}
	}
}
