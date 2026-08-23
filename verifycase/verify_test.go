package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/gate"
	"minesentry/internal/personnel"
)

// TestLocationCursorAfterAckDurable verifies that the gate upload cursor
// advances only after the acknowledgment is durable.
func TestLocationCursorAfterAckDurable(t *testing.T) {
	root := t.TempDir()
	acks, err := personnel.NewAckService(filepath.Join(root, "acks"))
	if err != nil {
		t.Fatal(err)
	}
	acks.SetQuota(1)
	cursor, err := gate.NewCursorService(filepath.Join(root, "cursor"))
	if err != nil {
		t.Fatal(err)
	}
	uploader := gate.NewUploader(acks, cursor)
	if _, err := uploader.Upload("G-1", 1, time.Now().UTC()); err == nil {
		t.Fatal("expected the ack write to fail")
	}
	current, err := cursor.Current("G-1")
	if err != nil {
		t.Fatal(err)
	}
	if current != 0 {
		t.Fatalf("upload cursor advanced to %d although the ack was not durable", current)
	}
}
