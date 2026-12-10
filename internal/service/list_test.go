package service

import (
	"os"
	"slices"
	"testing"

	"github.com/schmudu/fluidlist/internal/common"
)

// setUpListToDelete creates list "old" with two items while "default" stays current.
func setUpListToDelete(t *testing.T) (string, []string) {
	t.Helper()
	setUpWorkspace(t)
	AddList("old")
	UseList("old")
	AddItem("first", "2026-11-01", "")
	AddItem("second", "2026-12-01", "")
	listPath := buildListPath("old")
	hashes := readList(t, listPath)
	UseList("default")
	return listPath, hashes
}

func TestDeleteListRemovesListAndItems(t *testing.T) {
	listPath, hashes := setUpListToDelete(t)

	DeleteList("old")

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

	DeleteList("old")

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

	DeleteList("old")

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
