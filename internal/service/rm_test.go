package service

import (
	"slices"
	"testing"

	"github.com/schmudu/fluidlist/internal/common"
)

func TestRemoveItemsRemovesItemFromCurrentList(t *testing.T) {
	listPath := setUpWorkspace(t)
	AddItem("keep", "2026-11-01", "")
	AddItem("remove", "2026-12-01", "")
	hashes := readList(t, listPath)

	RemoveItems(listPath, []string{hashes[1][:10]})

	if after := readList(t, listPath); !slices.Equal(after, hashes[:1]) {
		t.Errorf("list after rm = %v, want %v", after, hashes[:1])
	}
	if common.FileExists(buildItemPath(hashes[1])) {
		t.Errorf("item file for removed item still exists")
	}
}

func TestRemoveItemsSkipsItemFromAnotherList(t *testing.T) {
	defaultListPath := setUpWorkspace(t)
	AddItem("default item", "2026-12-01", "")
	defaultHashes := readList(t, defaultListPath)
	AddList("other")
	UseList("other")
	otherListPath, err := GetCurrentListPath()
	if err != nil {
		t.Fatalf("GetCurrentListPath() returned error: %v", err)
	}

	RemoveItems(otherListPath, []string{defaultHashes[0][:10]})

	if !common.FileExists(buildItemPath(defaultHashes[0])) {
		t.Errorf("rm in list 'other' deleted the item file of an item in list 'default'")
	}
	if after := readList(t, defaultListPath); !slices.Equal(after, defaultHashes) {
		t.Errorf("default list after rm = %v, want %v", after, defaultHashes)
	}
}
