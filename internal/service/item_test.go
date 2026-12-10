package service

import (
	"encoding/json"
	"strings"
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
	item, err := buildItem("abc123", "2026-12-09,0,eggs, milk, and bread")
	if err != nil {
		t.Fatalf("buildItem() returned error: %v", err)
	}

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

func TestFormatItemsJsonEscapesSummaries(t *testing.T) {
	date, _ := time.Parse(time.DateOnly, "2026-12-09")
	items := []Item{
		{hash: "abc123", status: StatusInProgress, date: date, summary: `say "hi" to C:\temp`},
		{hash: "def456", status: StatusDone, date: date, summary: "plain"},
	}

	output, err := formatItemsJson(items, true, false, false, false)
	if err != nil {
		t.Fatalf("formatItemsJson() returned error: %v", err)
	}

	var parsed struct {
		Items []map[string]string `json:"items"`
	}
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, output)
	}
	if len(parsed.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(parsed.Items))
	}
	want := map[string]string{
		"summary": `say "hi" to C:\temp`,
		"sha":     "abc123",
		"date":    "2026-12-09",
		"status":  "in progress",
	}
	for key, value := range want {
		if parsed.Items[0][key] != value {
			t.Errorf("items[0][%q] = %q, want %q", key, parsed.Items[0][key], value)
		}
	}
}

func TestFormatItemsJsonFlags(t *testing.T) {
	items := []Item{{hash: "abc123", status: StatusTodo, summary: "task"}}

	tests := []struct {
		name                      string
		all, date, kanban, simple bool
		wantKeys                  []string
	}{
		{"default", false, false, false, false, []string{"summary", "sha"}},
		{"simple", false, false, false, true, []string{"summary"}},
		{"date", false, true, false, false, []string{"summary", "sha", "date"}},
		{"kanban", false, false, true, false, []string{"summary", "sha", "status"}},
		{"all", true, false, false, false, []string{"summary", "sha", "date", "status"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := formatItemsJson(items, tt.all, tt.date, tt.kanban, tt.simple)
			if err != nil {
				t.Fatalf("formatItemsJson() returned error: %v", err)
			}
			var parsed struct {
				Items []map[string]string `json:"items"`
			}
			if err := json.Unmarshal([]byte(output), &parsed); err != nil {
				t.Fatalf("output is not valid JSON: %v", err)
			}
			if len(parsed.Items[0]) != len(tt.wantKeys) {
				t.Errorf("got keys %v, want %v", parsed.Items[0], tt.wantKeys)
			}
			for _, key := range tt.wantKeys {
				if _, ok := parsed.Items[0][key]; !ok {
					t.Errorf("missing key %q in %v", key, parsed.Items[0])
				}
			}
		})
	}
}

func TestFormatItemsJsonEmptyList(t *testing.T) {
	output, err := formatItemsJson(nil, false, false, false, false)
	if err != nil {
		t.Fatalf("formatItemsJson() returned error: %v", err)
	}
	if output != "{\n    \"items\": []\n}" {
		t.Errorf("formatItemsJson(nil) = %q, want an empty items array", output)
	}
}

func TestFormatItemsYaml(t *testing.T) {
	date, _ := time.Parse(time.DateOnly, "2026-12-09")
	items := []Item{
		{hash: "1234567890abcdef", status: StatusInProgress, date: date, summary: `- note: "fix" #1 C:\temp`},
	}

	tests := []struct {
		name                                string
		all, date, kanban, fullHash, simple bool
		want                                string
	}{
		{"default", false, false, false, false, false,
			"items:\n- summary: \"- note: \\\"fix\\\" #1 C:\\\\temp\"\n  sha: \"1234567890\"\n"},
		{"simple", false, false, false, false, true,
			"items:\n- \"- note: \\\"fix\\\" #1 C:\\\\temp\"\n"},
		{"full hash", false, false, false, true, false,
			"items:\n- summary: \"- note: \\\"fix\\\" #1 C:\\\\temp\"\n  sha: \"1234567890abcdef\"\n"},
		{"all", true, false, false, false, false,
			"items:\n- summary: \"- note: \\\"fix\\\" #1 C:\\\\temp\"\n  sha: \"1234567890abcdef\"\n  date: \"Wed Dec  9 2026\"\n  status: \"in progress\"\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := formatItemsYaml(items, tt.all, tt.date, tt.kanban, tt.fullHash, tt.simple)
			if err != nil {
				t.Fatalf("formatItemsYaml() returned error: %v", err)
			}
			if got != tt.want {
				t.Errorf("formatItemsYaml() =\n%s\nwant\n%s", got, tt.want)
			}
			if strings.Contains(got, "\x1b") {
				t.Errorf("formatItemsYaml() output contains terminal escape codes: %q", got)
			}
		})
	}
}

func TestFormatItemsYamlEmptyList(t *testing.T) {
	got, err := formatItemsYaml(nil, false, false, false, false, false)
	if err != nil {
		t.Fatalf("formatItemsYaml() returned error: %v", err)
	}
	if got != "items: []\n" {
		t.Errorf("formatItemsYaml(nil) = %q, want %q", got, "items: []\n")
	}
}

func TestBuildItemRejectsMalformedContent(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"too few fields", "2026-12-09,0"},
		{"no delimiters", "just some text"},
		{"bad date", "not-a-date,0,summary"},
		{"non-numeric status", "2026-12-09,x,summary"},
		{"unknown status", "2026-12-09,7,summary"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := buildItem("abc123", tt.content); err == nil {
				t.Errorf("buildItem(%q) returned no error", tt.content)
			}
		})
	}
}
