package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/alarm"
	"minesentry/internal/gas"
	"minesentry/internal/siren"
)

// TestAlarmRetrySkipsConfirmed verifies that retrying a confirmed alarm does
// not fire the siren a second time.
func TestAlarmRetrySkipsConfirmed(t *testing.T) {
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
	reading := gas.Reading{Seq: 1, At: time.Now().UTC(), Value: 1.5, Unit: "%"}
	found, err := checker.Check(sensor.ID, reading)
	if err != nil {
		t.Fatal(err)
	}
	if found == nil {
		t.Fatal("over-limit reading did not create an alarm")
	}
	if err := service.Confirm(found.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.Retry(found.ID); err != nil {
		t.Fatal(err)
	}
	if got := sirens.Count(found.ID); got != 1 {
		t.Fatalf("confirmed alarm triggered the siren %d times", got)
	}
}
