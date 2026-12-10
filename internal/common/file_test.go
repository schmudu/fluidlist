package common

import (
	"os"
	"path/filepath"
	"testing"
)

// These tests would exit the whole test binary if the helpers still called log.Fatal.

func TestWriteFileBytesReturnsErrorOnFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-dir", "file")

	if err := WriteFileBytes(path, []byte("content")); err == nil {
		t.Errorf("WriteFileBytes(%s) returned no error", path)
	}
}

func TestWriteFileBytesWritesContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")

	if err := WriteFileBytes(path, []byte("content")); err != nil {
		t.Fatalf("WriteFileBytes() returned error: %v", err)
	}
	if got, _ := os.ReadFile(path); string(got) != "content" {
		t.Errorf("file content = %q, want %q", got, "content")
	}
}

func TestAppendToFileReturnsErrorOnFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-dir", "file")

	if err := AppendToFile(path, "line"); err == nil {
		t.Errorf("AppendToFile(%s) returned no error", path)
	}
}

func TestAppendToFileAppendsLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")

	for _, line := range []string{"first", "second"} {
		if err := AppendToFile(path, line); err != nil {
			t.Fatalf("AppendToFile() returned error: %v", err)
		}
	}
	if got, _ := os.ReadFile(path); string(got) != "first\nsecond\n" {
		t.Errorf("file content = %q, want %q", got, "first\nsecond\n")
	}
}

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "file")
	if err := os.WriteFile(filePath, []byte("content"), 0644); err != nil {
		t.Fatalf("writing file: %v", err)
	}

	tests := []struct {
		name string
		path string
		want bool
	}{
		{"existing file", filePath, true},
		{"directory", dir, false},
		{"missing file", filepath.Join(dir, "missing"), false},
		// Stat fails with ENOTDIR rather than ErrNotExist here, which used to panic.
		{"path through a file", filepath.Join(filePath, "child"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FileExists(tt.path); got != tt.want {
				t.Errorf("FileExists(%s) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestFileExistsInUnreadableDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read directories without permission")
	}
	dir := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "file"), nil, 0644); err != nil {
		t.Fatalf("writing file: %v", err)
	}
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0755) })

	if FileExists(filepath.Join(dir, "file")) {
		t.Errorf("FileExists() = true for a file that cannot be checked, want false")
	}
}
