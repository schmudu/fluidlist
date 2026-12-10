package service

import (
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/schmudu/fluidlist/internal/common"
)

// setUpListToDelete creates list "old" with two items while "default" stays current.
func setUpListToDelete(t *testing.T) (string, []string) {
	t.Helper()
	setUpWorkspace(t)
	must(t, AddList("old"))
	must(t, UseList("old"))
	must(t, AddItem("first", "2026-11-01", ""))
	must(t, AddItem("second", "2026-12-01", ""))
	listPath := buildListPath("old")
	hashes := readList(t, listPath)
	must(t, UseList("default"))
	return listPath, hashes
}

func TestDeleteListRemovesListAndItems(t *testing.T) {
	listPath, hashes := setUpListToDelete(t)

	if err := DeleteList("old"); err != nil {
		t.Fatalf("DeleteList() returned error: %v", err)
	}

	if common.FileExists(listPath) {
		t.Errorf("list file still exists after delete")
	}
	for _, hash := range hashes {
		if common.FileExists(buildItemPath(hash)) {
			t.Errorf("item file %s still exists after delete", hash)
		}
	}
}

func TestDeleteListToleratesMissingItemFile(t *testing.T) {
	listPath, hashes := setUpListToDelete(t)
	if err := os.Remove(buildItemPath(hashes[0])); err != nil {
		t.Fatalf("removing item file: %v", err)
	}

	if err := DeleteList("old"); err != nil {
		t.Fatalf("DeleteList() returned error: %v", err)
	}

	if common.FileExists(listPath) {
		t.Errorf("list file still exists after delete with an already-missing item")
	}
}

func TestDeleteListKeepsListWhenItemCannotBeDeleted(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can delete files in read-only directories")
	}
	listPath, hashes := setUpListToDelete(t)
	itemDir := GetItemsPath() + "/" + hashes[0][:HashMinLength]
	if err := os.Chmod(itemDir, 0555); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { os.Chmod(itemDir, 0755) })

	if err := DeleteList("old"); err == nil {
		t.Errorf("DeleteList() with an undeletable item returned no error")
	}

	if !common.FileExists(listPath) {
		t.Fatalf("list file was deleted even though one of its items could not be")
	}
	if !common.FileExists(buildItemPath(hashes[0])) {
		t.Errorf("item in read-only directory unexpectedly deleted")
	}
	// the undeletable item stays listed; the deleted one is dropped
	if after := readList(t, listPath); !slices.Equal(after, hashes[:1]) {
		t.Errorf("list after failed delete = %v, want %v", after, hashes[:1])
	}
}

func TestPrintListsShowsListsWhenContextIsBad(t *testing.T) {
	setUpWorkspace(t)
	must(t, AddList("work"))
	if err := os.WriteFile(GetWorkspaceDir()+"/"+ContextFile, nil, 0644); err != nil {
		t.Fatalf("emptying context file: %v", err)
	}

	var err error
	stdout, stderr := captureOutput(t, func() { err = PrintLists() })

	if err != nil {
		t.Errorf("PrintLists() returned error: %v", err)
	}
	if !strings.Contains(stderr, "WARNING:") {
		t.Errorf("PrintLists() stderr missing warning:\n%s", stderr)
	}
	for _, want := range []string{"  default\n", "  work\n"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("PrintLists() stdout missing %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "* ") {
		t.Errorf("PrintLists() marked a list as current despite a bad context:\n%s", stdout)
	}
}

// captureOutput runs fn and returns what it printed to stdout and stderr.
func captureOutput(t *testing.T, fn func()) (string, string) {
	t.Helper()
	stdoutReader, stdoutWriter, err := os.Pipe()
	if err != nil {
		t.Fatalf("creating pipe: %v", err)
	}
	stderrReader, stderrWriter, err := os.Pipe()
	if err != nil {
		t.Fatalf("creating pipe: %v", err)
	}
	originalStdout, originalStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdoutWriter, stderrWriter
	defer func() { os.Stdout, os.Stderr = originalStdout, originalStderr }()

	fn()

	stdoutWriter.Close()
	stderrWriter.Close()
	stdout, err := io.ReadAll(stdoutReader)
	if err != nil {
		t.Fatalf("reading captured stdout: %v", err)
	}
	stderr, err := io.ReadAll(stderrReader)
	if err != nil {
		t.Fatalf("reading captured stderr: %v", err)
	}
	return string(stdout), string(stderr)
}
