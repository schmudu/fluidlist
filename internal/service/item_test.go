package service

import (
	"testing"
	"time"
)

func TestNewItemHashIsUniqueForRapidCalls(t *testing.T) {
	const count = 1000
	seen := make(map[string]bool, count)

	for i := 0; i < count; i++ {
		hash, err := newItemHash()
		if err != nil {
			t.Fatalf("newItemHash() returned error: %v", err)
		}
		if len(hash) != HashFullLength {
			t.Fatalf("newItemHash() length = %d, want %d", len(hash), HashFullLength)
		}
		if seen[hash] {
			t.Fatalf("newItemHash() returned duplicate hash %s after %d calls", hash, i)
		}
		seen[hash] = true
	}
}

func TestFindItemIndex(t *testing.T) {
	day := func(date string) time.Time {
		parsed, err := time.Parse(time.DateOnly, date)
		if err != nil {
			t.Fatalf("bad test date %q: %v", date, err)
		}
		return parsed
	}
	dates := map[string]time.Time{
		"nov01":  day("2026-11-01"),
		"dec01":  day("2026-12-01"),
		"dec09a": day("2026-12-09"),
		"dec09b": day("2026-12-09"),
		"dec20":  day("2026-12-20"),
	}
	dateOf := func(hash string) time.Time { return dates[hash] }
	afternoonDec09 := time.Date(2026, 12, 9, 15, 30, 0, 0, time.Local)

	tests := []struct {
		name     string
		itemDate time.Time
		list     []string
		want     int
	}{
		{"empty list", day("2026-12-09"), nil, 0},
		{"single older item appends", day("2026-12-09"), []string{"dec01"}, 1},
		{"single newer item prepends", day("2026-11-15"), []string{"dec01"}, 0},
		{"newest appends after last of many", day("2026-12-20"), []string{"nov01", "dec01", "dec09a"}, 3},
		{"oldest goes first", day("2026-10-01"), []string{"nov01", "dec01", "dec09a"}, 0},
		{"middle date", day("2026-11-15"), []string{"nov01", "dec01", "dec09a", "dec20"}, 1},
		{"same day goes after existing same-day items", day("2026-12-09"), []string{"nov01", "dec09a", "dec09b", "dec20"}, 3},
		{"time of day is ignored", afternoonDec09, []string{"nov01", "dec09a", "dec09b", "dec20"}, 3},
		{"afternoon item appends after morning item", afternoonDec09, []string{"nov01", "dec01", "dec09a"}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findItemIndex(tt.itemDate, tt.list, dateOf)
			if got != tt.want {
				t.Errorf("findItemIndex() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestFormatItemDate(t *testing.T) {
	tests := []struct {
		date string
		want string
	}{
		{"2026-01-15", "Thu Jan 15 2026"},
		{"2026-11-01", "Sun Nov  1 2026"},
		{"2026-12-09", "Wed Dec  9 2026"},
	}

	for _, tt := range tests {
		date, err := time.Parse(time.DateOnly, tt.date)
		if err != nil {
			t.Fatalf("bad test date %q: %v", tt.date, err)
		}
		if got := formatItemDate(date); got != tt.want {
			t.Errorf("formatItemDate(%s) = %q, want %q", tt.date, got, tt.want)
		}
	}
}

func TestBuildItemKeepsCommasInSummary(t *testing.T) {
	item := buildItem("abc123", "2026-12-09,0,eggs, milk, and bread")

	if item.summary != "eggs, milk, and bread" {
		t.Errorf("summary = %q, want %q", item.summary, "eggs, milk, and bread")
	}
	if item.status != StatusTodo {
		t.Errorf("status = %v, want %v", item.status, StatusTodo)
	}
	if want := "2026-12-09"; item.date.Format(time.DateOnly) != want {
		t.Errorf("date = %s, want %s", item.date.Format(time.DateOnly), want)
	}
}
