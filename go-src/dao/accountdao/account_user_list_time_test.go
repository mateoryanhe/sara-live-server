package accountdao

import (
	"testing"
	"time"
)

func TestUserListCreatedRangeUTCOffset(t *testing.T) {
	start, end, ok := userListCreatedRange("2026-12-01 16:00:00", "2026-12-02 16:00:00")
	if !ok {
		t.Fatal("expected range")
	}
	wantStart := time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, 12, 2, 16, 0, 0, 0, time.UTC)
	if !start.Equal(wantStart) || !end.Equal(wantEnd) {
		t.Fatalf("got %s .. %s", start, end)
	}
}

func TestUserListCreatedRangeDateOnlyIncludesEndDay(t *testing.T) {
	start, end, ok := userListCreatedRange("2026-12-02", "2026-12-02")
	if !ok {
		t.Fatal("expected range")
	}
	if !start.Equal(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("start %s", start)
	}
	if !end.Equal(time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("end %s", end)
	}
}
