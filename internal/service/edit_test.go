package service

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// setUpWorkspace creates a workspace in a temporary HOME and returns the current list's path.
func setUpWorkspace(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	must(t, InitializeWorkspace())
	listPath, err := GetCurrentListPath()
	if err != nil {
		t.Fatalf("GetCurrentListPath() returned error: %v", err)
	}
	return listPath
}

// must fails the test immediately if a setup step returns an error.
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("setup step failed: %v", err)
	}
}

func readList(t *testing.T, listPath string) []string {
	t.Helper()
	content, err := os.ReadFile(listPath)
	if err != nil {
		t.Fatalf("reading list: %v", err)
	}
	return slices.DeleteFunc(strings.Split(string(content), "\n"), func(line string) bool { return line == "" })
}

func TestEditItemDateMovesItemInList(t *testing.T) {
	listPath := setUpWorkspace(t)
	must(t, AddItem("older", "2026-11-01", ""))
	must(t, AddItem("newer", "2026-12-01", ""))
	before := readList(t, listPath)

	if err := EditItem(before[0], "2026-12-05", "", ""); err != nil {
		t.Fatalf("EditItem() returned error: %v", err)
	}

	after := readList(t, listPath)
	if !slices.Equal(after, []string{before[1], before[0]}) {
		t.Errorf("list after edit = %v, want %v", after, []string{before[1], before[0]})
	}
	item, err := getItemObject(before[0])
	if err != nil {
		t.Fatalf("getItemObject() returned error: %v", err)
	}
	if got := item.date.Format(time.DateOnly); got != "2026-12-05" {
		t.Errorf("item date = %s, want 2026-12-05", got)
	}
}

func TestEditItemFailureLeavesListUnchanged(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read files without read permission")
	}
	listPath := setUpWorkspace(t)
	must(t, AddItem("older", "2026-11-01", ""))
	must(t, AddItem("newer", "2026-12-01", ""))
	before := readList(t, listPath)

	// Make the item unreadable so editItem fails.
	itemPath := buildItemPath(before[0])
	if err := os.Chmod(itemPath, 0); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { os.Chmod(itemPath, 0644) })

	if err := EditItem(before[0], "2026-12-05", "", ""); err == nil {
		t.Errorf("EditItem() on an unreadable item returned no error")
	}

	if after := readList(t, listPath); !slices.Equal(after, before) {
		t.Errorf("list changed after failed edit: got %v, want %v", after, before)
	}
}

func TestAddItemRejectsMultiLineSummary(t *testing.T) {
	listPath := setUpWorkspace(t)

	if err := AddItem("first line\nsecond line", "", ""); err == nil {
		t.Errorf("AddItem() with a multi-line summary returned no error")
	}

	if items := readList(t, listPath); len(items) != 0 {
		t.Errorf("list has %d items after adding a multi-line summary, want 0", len(items))
	}
}

func TestAddItemRejectsEmptySummary(t *testing.T) {
	listPath := setUpWorkspace(t)

	if err := AddItem("", "", ""); err == nil {
		t.Errorf("AddItem() with an empty summary returned no error")
	}

	if items := readList(t, listPath); len(items) != 0 {
		t.Errorf("list has %d items after adding an empty summary, want 0", len(items))
	}
}

func TestAddItemKeepsFutureDatesInOrder(t *testing.T) {
	listPath := setUpWorkspace(t)

	must(t, AddItem("february", "2099-02-01", ""))
	must(t, AddItem("today", "", ""))
	must(t, AddItem("january", "2099-01-01", ""))
	must(t, AddItem("march", "2099-03-01", ""))

	var summaries []string
	for _, hash := range readList(t, listPath) {
		item, err := getItemObject(hash)
		if err != nil {
			t.Fatalf("getItemObject(%s) returned error: %v", hash, err)
		}
		summaries = append(summaries, item.summary)
	}
	want := []string{"today", "january", "february", "march"}
	if !slices.Equal(summaries, want) {
		t.Errorf("list order = %v, want %v", summaries, want)
	}
}

func TestLoadListItemsSkipsUnreadableItems(t *testing.T) {
	setUpWorkspace(t)
	must(t, AddItem("good", "2026-11-01", ""))
	must(t, AddItem("empty file", "2026-11-02", ""))
	must(t, AddItem("missing file", "2026-11-03", ""))
	must(t, AddItem("malformed", "2026-11-04", ""))
	listPath, _ := GetCurrentListPath()
	hashes := readList(t, listPath)

	if err := os.WriteFile(buildItemPath(hashes[1]), nil, 0644); err != nil {
		t.Fatalf("emptying item file: %v", err)
	}
	if err := os.Remove(buildItemPath(hashes[2])); err != nil {
		t.Fatalf("removing item file: %v", err)
	}
	if err := os.WriteFile(buildItemPath(hashes[3]), []byte("garbage"), 0644); err != nil {
		t.Fatalf("corrupting item file: %v", err)
	}

	items := loadListItems(hashes)

	if len(items) != 1 || items[0].summary != "good" {
		t.Errorf("loadListItems() = %v, want only the readable item", items)
	}
}

func TestAddItemWriteFailureLeavesListUnchanged(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write to read-only directories")
	}
	listPath := setUpWorkspace(t)
	must(t, AddItem("existing", "2026-11-01", ""))
	before := readList(t, listPath)

	// Make the items directory read-only so the new item cannot be saved.
	itemsPath := GetItemsPath()
	if err := os.Chmod(itemsPath, 0555); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { os.Chmod(itemsPath, 0755) })

	if err := AddItem("new", "2026-12-01", ""); err == nil {
		t.Errorf("AddItem() with a read-only items directory returned no error")
	}

	if after := readList(t, listPath); !slices.Equal(after, before) {
		t.Errorf("list changed after failed add: got %v, want %v", after, before)
	}
}

func TestEditItemSkipsItemFromAnotherList(t *testing.T) {
	defaultListPath := setUpWorkspace(t)
	must(t, AddItem("default item", "2026-11-01", ""))
	defaultHashes := readList(t, defaultListPath)
	must(t, AddList("other"))
	must(t, UseList("other"))
	otherListPath, err := GetCurrentListPath()
	if err != nil {
		t.Fatalf("GetCurrentListPath() returned error: %v", err)
	}

	if err := EditItem(defaultHashes[0][:10], "2026-12-05", "todo", ""); err == nil {
		t.Errorf("EditItem() on an item in another list returned no error")
	}

	if items := readList(t, otherListPath); len(items) != 0 {
		t.Errorf("list 'other' after edit = %v, want it empty", items)
	}
	item, err := getItemObject(defaultHashes[0])
	if err != nil {
		t.Fatalf("getItemObject() returned error: %v", err)
	}
	if got := item.date.Format(time.DateOnly); got != "2026-11-01" || item.status != getDefaultStatus() {
		t.Errorf("item changed by edit from another list: date %s, status %v", got, item.status)
	}
}
