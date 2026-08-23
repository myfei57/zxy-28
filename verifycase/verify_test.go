package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/gas"
	"minesentry/internal/report"
)

// TestGasWindowAfterSummaryDurable verifies that a gas statistics window is
// marked closed only after its summary is durable.
func TestGasWindowAfterSummaryDurable(t *testing.T) {
	root := t.TempDir()
	windows, err := report.NewWindowService(
		filepath.Join(root, "windows"), filepath.Join(root, "summaries"),
	)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC()
	if _, err := windows.Record("M1", gas.KindGas, "morning", at, 0.6, false); err != nil {
		t.Fatal(err)
	}
	windows.Summarizer().SetQuota(1)
	if _, err := windows.Close("M1", gas.KindGas, "morning", at); err == nil {
		t.Fatal("expected the summary write to fail")
	}
	window, ok := windows.Find("M1", gas.KindGas, "morning")
	if !ok {
		t.Fatal("window missing")
	}
	if window.Status != report.WindowOpen {
		t.Fatalf("window marked %q although its summary was not durable", window.Status)
	}
}
