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
