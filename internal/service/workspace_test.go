package service

import (
	"os"
	"slices"
	"testing"
)

func TestInitializeWorkspaceAgainKeepsListsAndContext(t *testing.T) {
	defaultListPath := setUpWorkspace(t)
	must(t, AddItem("keep me", "2026-12-01", ""))
	must(t, AddList("work"))
	must(t, UseList("work"))
	itemsBefore := readList(t, defaultListPath)

	if err := InitializeWorkspace(); err != nil {
		t.Fatalf("InitializeWorkspace() again returned error: %v", err)
	}

	if itemsAfter := readList(t, defaultListPath); !slices.Equal(itemsAfter, itemsBefore) {
		t.Errorf("default list after re-init = %v, want %v", itemsAfter, itemsBefore)
	}
	if context, err := GetContext(); err != nil || context != "work" {
		t.Errorf("current list after re-init = %q (err %v), want %q", context, err, "work")
	}
}

func TestInitializeWorkspaceRecreatesMissingItemsDir(t *testing.T) {
	setUpWorkspace(t)
	if err := os.Remove(GetItemsPath()); err != nil {
		t.Fatalf("removing items dir: %v", err)
	}

	if err := InitializeWorkspace(); err != nil {
		t.Fatalf("InitializeWorkspace() returned error: %v", err)
	}

	if info, err := os.Stat(GetItemsPath()); err != nil || !info.IsDir() {
		t.Errorf("items dir missing after re-init: %v", err)
	}
}
