package model

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupChannelOrderTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite memory db: %v", err)
	}
	if err := db.AutoMigrate(&Channel{}, &Ability{}); err != nil {
		t.Fatalf("failed to migrate test db: %v", err)
	}
	prevDB := DB
	DB = db
	t.Cleanup(func() {
		DB = prevDB
	})
}

func getOrderedChannelIDs(t *testing.T) []int {
	t.Helper()
	channels, err := GetAllChannels(0, 0, "all_without_key")
	if err != nil {
		t.Fatalf("GetAllChannels failed: %v", err)
	}
	ids := make([]int, len(channels))
	for i, ch := range channels {
		ids[i] = ch.Id
	}
	return ids
}

func assertIntSliceEqual(t *testing.T, got, want []int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("length mismatch: got %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("mismatch at index %d: got %v, want %v", i, got, want)
		}
	}
}

func TestChannelOrdering(t *testing.T) {
	setupChannelOrderTestDB(t)

	initial := []Channel{
		{Name: "ch1", Key: "k1", Models: "gpt-4", Group: "default"},
		{Name: "ch2", Key: "k2", Models: "gpt-4", Group: "default"},
		{Name: "ch3", Key: "k3", Models: "gpt-4", Group: "default"},
		{Name: "ch4", Key: "k4", Models: "gpt-4", Group: "default"},
	}
	if err := BatchInsertChannels(initial); err != nil {
		t.Fatalf("BatchInsertChannels failed: %v", err)
	}

	// Default order before custom sorting is id desc: [4, 3, 2, 1]
	assertIntSliceEqual(t, getOrderedChannelIDs(t), []int{4, 3, 2, 1})

	// Pin channel 1 to top -> [1, 4, 3, 2]
	if err := PinChannelToTop(1); err != nil {
		t.Fatalf("PinChannelToTop failed: %v", err)
	}
	assertIntSliceEqual(t, getOrderedChannelIDs(t), []int{1, 4, 3, 2})

	// Move channel 2 to channel 4's position -> [1, 2, 4, 3]
	if err := MoveChannelOrder(2, 4); err != nil {
		t.Fatalf("MoveChannelOrder failed: %v", err)
	}
	assertIntSliceEqual(t, getOrderedChannelIDs(t), []int{1, 2, 4, 3})

	// Move channel 1 down to channel 4's position -> [2, 4, 1, 3]
	if err := MoveChannelOrder(1, 4); err != nil {
		t.Fatalf("MoveChannelOrder failed: %v", err)
	}
	assertIntSliceEqual(t, getOrderedChannelIDs(t), []int{2, 4, 1, 3})

	// Reorder full list explicitly -> [3, 1, 4, 2]
	if err := ReorderChannels([]int{3, 1, 4, 2}); err != nil {
		t.Fatalf("ReorderChannels failed: %v", err)
	}
	assertIntSliceEqual(t, getOrderedChannelIDs(t), []int{3, 1, 4, 2})

	// Newly inserted channel should appear at the top once custom ordering is active
	newCh := &Channel{Name: "ch5", Key: "k5", Models: "gpt-4", Group: "default"}
	if err := newCh.Insert(); err != nil {
		t.Fatalf("Insert failed: %v", err)
	}
	assertIntSliceEqual(t, getOrderedChannelIDs(t), []int{5, 3, 1, 4, 2})

	// Reset restores id desc -> [5, 4, 3, 2, 1]
	if err := ResetChannelOrder(); err != nil {
		t.Fatalf("ResetChannelOrder failed: %v", err)
	}
	assertIntSliceEqual(t, getOrderedChannelIDs(t), []int{5, 4, 3, 2, 1})
}
