package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestCreateIPBlock(t *testing.T) {
	db := newTestDB(t)

	b, err := db.CreateIPBlock("10.0.0.1", "Manual block", nil)
	if err != nil {
		t.Fatal(err)
	}
	if b.IP != "10.0.0.1" {
		t.Fatalf("expected 10.0.0.1, got %s", b.IP)
	}
}

func TestGetActiveIPBlock(t *testing.T) {
	db := newTestDB(t)

	db.CreateIPBlock("10.0.0.2", "Bad actor", nil)

	b, err := db.GetActiveIPBlock("10.0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	if b == nil {
		t.Fatal("expected active block")
	}
}

func TestGetActiveIPBlockExpired(t *testing.T) {
	db := newTestDB(t)

	// Block with past expiry
	past, _ := models.ParseTimestamp("2020-01-01T00:00:00Z")
	db.CreateIPBlock("10.0.0.3", "Old block", &past)

	_, err := db.GetActiveIPBlock("10.0.0.3")
	if err == nil {
		t.Fatal("expected error for expired block")
	}
}

func TestGetActiveIPBlockNonexistent(t *testing.T) {
	db := newTestDB(t)

	_, err := db.GetActiveIPBlock("10.0.0.99")
	if err == nil {
		t.Fatal("expected error for nonexistent IP")
	}
}

func TestListIPBlocks(t *testing.T) {
	db := newTestDB(t)

	db.CreateIPBlock("10.0.0.1", "Reason 1", nil)
	db.CreateIPBlock("10.0.0.2", "Reason 2", nil)

	blocks, err := db.ListIPBlocks()
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(blocks))
	}
}

func TestDeleteIPBlock(t *testing.T) {
	db := newTestDB(t)

	db.CreateIPBlock("10.0.0.5", "Temporary", nil)
	if err := db.DeleteIPBlock("10.0.0.5"); err != nil {
		t.Fatal(err)
	}

	blocks, _ := db.ListIPBlocks()
	if len(blocks) != 0 {
		t.Fatal("expected 0 blocks after delete")
	}
}
