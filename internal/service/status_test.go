package service

import "testing"

func TestParseStatusOrDefault(t *testing.T) {
	tests := []struct {
		input   string
		want    Status
		wantErr bool
	}{
		{"", getDefaultStatus(), false},
		{"todo", StatusTodo, false},
		{"TODO", StatusTodo, false},
		{"in-progress", StatusInProgress, false},
		{"in progress", StatusInProgress, false},
		{"progress", StatusInProgress, false},
		{"done", StatusDone, false},
		{"blocked", StatusTodo, true},
	}

	for _, tt := range tests {
		got, err := parseStatusOrDefault(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("parseStatusOrDefault(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && got != tt.want {
			t.Errorf("parseStatusOrDefault(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
