package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/report"
)

// TestShiftReportAfterFileDurable verifies that a shift report is marked
// generated only after its file is durable.
func TestShiftReportAfterFileDurable(t *testing.T) {
	root := t.TempDir()
	reports, err := report.NewReportRegistry(filepath.Join(root, "reports"))
	if err != nil {
		t.Fatal(err)
	}
	files := report.NewFileWriter(filepath.Join(root, "files"))
	windows, err := report.NewWindowService(
		filepath.Join(root, "windows"), filepath.Join(root, "summaries"),
	)
	if err != nil {
		t.Fatal(err)
	}
	builder := report.NewBuilder(reports, files, windows)
	files.SetQuota(1)
	if _, err := builder.Build("M1", "morning", time.Now().UTC()); err == nil {
		t.Fatal("expected the report file write to fail")
	}
	all := reports.All()
	if len(all) != 1 {
		t.Fatalf("expected one draft report, got %d", len(all))
	}
	if all[0].Status != report.StatusDraft {
		t.Fatalf("report marked %q although its file was not durable", all[0].Status)
	}
}
