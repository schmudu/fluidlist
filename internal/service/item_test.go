package service

import "testing"

func TestNewItemHashIsUniqueForRapidCalls(t *testing.T) {
	const count = 1000
	seen := make(map[string]bool, count)

	for i := 0; i < count; i++ {
		hash, err := newItemHash()
		if err != nil {
			t.Fatalf("newItemHash() returned error: %v", err)
		}
		if len(hash) != HashFullLength {
			t.Fatalf("newItemHash() length = %d, want %d", len(hash), HashFullLength)
		}
		if seen[hash] {
			t.Fatalf("newItemHash() returned duplicate hash %s after %d calls", hash, i)
		}
		seen[hash] = true
	}
}
