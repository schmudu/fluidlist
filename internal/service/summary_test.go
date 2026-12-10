package service

import "testing"

func TestParseSummary(t *testing.T) {
	tests := []struct {
		name    string
		summary string
		wantErr bool
	}{
		{"plain", "buy milk", false},
		{"with comma", "eggs, milk", false},
		{"empty", "", true},
		{"newline", "first line\nsecond line", true},
		{"carriage return", "first line\rsecond line", true},
		{"windows line ending", "first line\r\nsecond line", true},
		{"trailing newline", "buy milk\n", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSummary(tt.summary)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseSummary(%q) error = %v, wantErr %v", tt.summary, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.summary {
				t.Errorf("ParseSummary(%q) = %q, want %q", tt.summary, got, tt.summary)
			}
		})
	}
}
