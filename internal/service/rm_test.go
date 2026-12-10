package service

import (
	"os"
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

func TestValidateHash(t *testing.T) {
	fullHash := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	tests := []struct {
		hash    string
		wantErr bool
	}{
		{"abcd", false},
		{"0123456789", false},
		{fullHash, false},
		{"abc", true},
		{fullHash + "0", true},
		{"ABCDEF", true},
		{"abcdxyz", true},
		{"..//context", true},
		{"../lists/default", true},
		{"abcd/ef", true},
	}

	for _, tt := range tests {
		if err := validateHash(tt.hash); (err != nil) != tt.wantErr {
			t.Errorf("validateHash(%q) error = %v, wantErr %v", tt.hash, err, tt.wantErr)
		}
	}
}

func TestRemoveItemsIgnoresPathLikeHash(t *testing.T) {
	listPath := setUpWorkspace(t)
	contextPath := GetWorkspaceDir() + "/" + ContextFile
	// Put "context" in the list so the current-list check alone would not stop it.
	if err := os.WriteFile(listPath, []byte("..//context\n"), 0644); err != nil {
		t.Fatalf("writing list: %v", err)
	}

	RemoveItems(listPath, []string{"..//context"})

	if !common.FileExists(contextPath) {
		t.Errorf("rm with a path-like hash deleted %s", contextPath)
	}
}

func TestGetFullHashAcceptsMinimumLength(t *testing.T) {
	listPath := setUpWorkspace(t)
	AddItem("only item", "2026-12-01", "")
	hash := readList(t, listPath)[0]

	got, err := getFullHash(hash[:HashMinLength])
	if err != nil {
		t.Fatalf("getFullHash(%q) returned error: %v", hash[:HashMinLength], err)
	}
	if got != hash {
		t.Errorf("getFullHash(%q) = %s, want %s", hash[:HashMinLength], got, hash)
	}
}

func TestRemoveItemsKeepsItemListedWhenFileCannotBeDeleted(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can delete files in read-only directories")
	}
	listPath := setUpWorkspace(t)
	AddItem("stuck", "2026-12-01", "")
	hashes := readList(t, listPath)
	itemDir := GetItemsPath() + "/" + hashes[0][:HashMinLength]
	if err := os.Chmod(itemDir, 0555); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { os.Chmod(itemDir, 0755) })

	RemoveItems(listPath, []string{hashes[0][:10]})

	if after := readList(t, listPath); !slices.Equal(after, hashes) {
		t.Errorf("list after failed rm = %v, want %v", after, hashes)
	}
}
