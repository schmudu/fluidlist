package service

import (
	"os"
	"strings"
	"testing"
)

func TestGetContextRejectsBadContextFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"empty file", ""},
		{"blank first line", "\ndefault"},
		{"path-like name", "../items"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpWorkspace(t)
			if err := os.WriteFile(GetWorkspaceDir()+"/"+ContextFile, []byte(tt.content), 0644); err != nil {
				t.Fatalf("writing context file: %v", err)
			}

			if _, err := GetContext(); err == nil {
				t.Errorf("GetContext() returned no error for context %q", tt.content)
			}
			if _, err := GetCurrentListPath(); err == nil {
				t.Errorf("GetCurrentListPath() returned no error for context %q", tt.content)
			}
		})
	}
}

func TestGetContextMissingFileSuggestsInit(t *testing.T) {
	setUpWorkspace(t)
	if err := os.Remove(GetWorkspaceDir() + "/" + ContextFile); err != nil {
		t.Fatalf("removing context file: %v", err)
	}

	_, err := GetContext()
	if err == nil || !strings.Contains(err.Error(), "fl init") {
		t.Errorf("GetContext() error = %v, want one mentioning 'fl init'", err)
	}
}

func TestGetCurrentListPathUsesContext(t *testing.T) {
	setUpWorkspace(t)
	must(t, AddList("work"))
	must(t, UseList("work"))

	got, err := GetCurrentListPath()
	if err != nil {
		t.Fatalf("GetCurrentListPath() returned error: %v", err)
	}
	if want := buildListPath("work"); got != want {
		t.Errorf("GetCurrentListPath() = %s, want %s", got, want)
	}
}
