package report

import (
	"fmt"
	"strings"
	"time"
)

// Builder composes shift reports: the report file is durable before the
// generated marker is persisted.
type Builder struct {
	reports *ReportRegistry
	files   *FileWriter
	windows *WindowService
}

// NewBuilder wires the report builder.
func NewBuilder(reports *ReportRegistry, files *FileWriter, windows *WindowService) *Builder {
	return &Builder{reports: reports, files: files, windows: windows}
}

// Build creates a draft report, writes its file durably and only then marks
// it generated. The generated marker is never persisted before the file is
// on disk, so a failed write leaves the report in draft rather than
// advertising a generated report with no (or partial) file behind it.
func (b *Builder) Build(mineID, shift string, at time.Time) (ShiftReport, error) {
	report, err := b.reports.Create(mineID, shift, at)
	if err != nil {
		return ShiftReport{}, err
	}
	content := b.compose(report, b.windows.List(mineID, shift))
	path, err := b.files.Write(report.ID, content)
	if err != nil {
		return ShiftReport{}, err
	}
	report, err = b.reports.MarkGenerated(report.ID, path)
	if err != nil {
		return ShiftReport{}, err
	}
	return report, nil
}

// compose renders the report body from its closed windows.
func (b *Builder) compose(report ShiftReport, windows []GasWindow) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "MineSentry shift report %s\n", report.ID)
	fmt.Fprintf(&builder, "mine=%s shift=%s at=%s\n", report.MineID, report.Shift, report.At.Format(time.RFC3339))
	for _, window := range windows {
		fmt.Fprintf(&builder, "%s/%s values=%d exceeds=%d max=%.3f\n",
			window.Kind, window.Shift, window.ValueCount, window.ExceedCount, window.MaxValue)
	}
	return builder.String()
}
