package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"minesentry/internal/gas"
)

// TestGasStateAfterRecordDurable verifies that the sensor flips to over-limit
// only after its over-limit record is durable.
func TestGasStateAfterRecordDurable(t *testing.T) {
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
	records.SetQuota(1)
	status := gas.NewStatusService(sensors, records)
	record := gas.ExceedRecord{
		ID:          "rec-1",
		SensorID:    sensor.ID,
		Seq:         1,
		At:          time.Now().UTC(),
		Value:       1.2,
		Threshold:   1.0,
		RuleVersion: 1,
	}
	if err := status.SetState(sensor.ID, gas.StatusOverLimit, record); err == nil {
		t.Fatal("expected the record write to fail")
	}
	current, ok := sensors.Get(sensor.ID)
	if !ok {
		t.Fatal("sensor disappeared")
	}
	if current.Status != gas.StatusNormal {
		t.Fatalf("sensor flipped to %q although the record was not durable", current.Status)
	}
	if got := records.Count(); got != 0 {
		t.Fatalf("expected no over-limit record, got %d", got)
	}
}
