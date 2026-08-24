package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/alarm"
	"minesentry/internal/gas"
	"minesentry/internal/siren"
)

// TestGasThresholdCurrentVersion verifies that alarm evaluation reads the
// currently effective threshold version after a rule publish.
func TestGasThresholdCurrentVersion(t *testing.T) {
	root := t.TempDir()
	sensors, err := gas.NewSensorRegistry(filepath.Join(root, "sensors"))
	if err != nil {
		t.Fatal(err)
	}
	sensor, err := sensors.Create("M1", "P1", "S-GAS", gas.KindGas, "%")
	if err != nil {
		t.Fatal(err)
	}
	records := gas.NewRecordStore(filepath.Join(root, "records"))
	status := gas.NewStatusService(sensors, records)
	rules, err := gas.NewRuleService(filepath.Join(root, "rules"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rules.Publish("M1", gas.KindGas, 1.0); err != nil {
		t.Fatal(err)
	}
	alarms, err := alarm.NewRegistry(filepath.Join(root, "alarms"))
	if err != nil {
		t.Fatal(err)
	}
	devices, err := siren.NewDeviceRegistry(filepath.Join(root, "devices"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := devices.Create("M1", "SD-1"); err != nil {
		t.Fatal(err)
	}
	sirens := siren.NewService(filepath.Join(root, "siren-log"), devices)
	service := alarm.NewService(alarms, sirens)
	checker := alarm.NewChecker(sensors, status, rules, alarms, service)
	if _, err := rules.Publish("M1", gas.KindGas, 0.8); err != nil {
		t.Fatal(err)
	}
	reading := gas.Reading{Seq: 1, At: time.Now().UTC(), Value: 0.9, Unit: "%"}
	found, err := checker.Check(sensor.ID, reading)
	if err != nil {
		t.Fatal(err)
	}
	if found == nil {
		t.Fatal("reading 0.9 above the current 0.8 threshold was not flagged")
	}
}
