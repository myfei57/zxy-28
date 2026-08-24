// Command minesentry runs the MineSentry mine safety and environment
// monitoring console: sensors sample and persist readings, alarm evaluation
// fires sirens, personnel locations stream through the gate, shift reports
// aggregate gas windows and every step is recorded into the audit trail.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"minesentry/internal/alarm"
	"minesentry/internal/audit"
	"minesentry/internal/console"
	"minesentry/internal/gas"
	"minesentry/internal/gate"
	"minesentry/internal/mine"
	"minesentry/internal/ns"
	"minesentry/internal/personnel"
	"minesentry/internal/quota"
	"minesentry/internal/report"
	"minesentry/internal/siren"
)

func main() {
	var (
		dataDir string
		addr    string
	)
	flag.StringVar(&dataDir, "data", "data", "directory that keeps all durable files")
	flag.StringVar(&addr, "addr", ":8080", "HTTP listen address")
	flag.Parse()

	root, err := filepath.Abs(dataDir)
	if err != nil {
		log.Fatalf("resolve data dir: %v", err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	deps, err := buildDependencies(root)
	if err != nil {
		log.Fatalf("build dependencies: %v", err)
	}
	seedDemoData(deps)

	handler := console.New(deps)
	log.Printf("MineSentry console listening on %s, data=%s", addr, root)
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("serve: %v", err)
	}
}

// buildDependencies wires every durable store and domain service under root.
func buildDependencies(root string) (console.Deps, error) {
	deps := console.Deps{
		Clock: time.Now,
	}
	var err error
	if deps.NS, err = ns.NewRegistry(filepath.Join(root, "namespaces")); err != nil {
		return deps, err
	}
	if deps.Mines, err = mine.NewRegistry(filepath.Join(root, "mines"), deps.NS); err != nil {
		return deps, err
	}
	if deps.Monitors, err = mine.NewMonitorRegistry(filepath.Join(root, "monitors")); err != nil {
		return deps, err
	}
	if deps.Persons, err = personnel.NewRegistry(filepath.Join(root, "persons")); err != nil {
		return deps, err
	}
	if deps.Quotas, err = quota.NewLedger(filepath.Join(root, "quota")); err != nil {
		return deps, err
	}
	if deps.Audit, err = audit.NewRecorder(filepath.Join(root, "audit")); err != nil {
		return deps, err
	}
	if deps.States, err = personnel.NewStateService(filepath.Join(root, "personnel-state")); err != nil {
		return deps, err
	}
	if deps.Cursors, err = personnel.NewCursorService(filepath.Join(root, "personnel-cursor")); err != nil {
		return deps, err
	}
	if deps.Acks, err = personnel.NewAckService(filepath.Join(root, "ack")); err != nil {
		return deps, err
	}
	if deps.Appender, err = personnel.NewAppender(
		filepath.Join(root, "locations"),
		deps.Persons,
		deps.Cursors,
		deps.Quotas,
		deps.Audit,
	); err != nil {
		return deps, err
	}
	deps.Appender.SetState(deps.States)
	deps.Exits = personnel.NewExitService(deps.Appender, deps.States, deps.Quotas, deps.Audit, deps.Persons)

	if deps.Sensors, err = gas.NewSensorRegistry(filepath.Join(root, "sensors")); err != nil {
		return deps, err
	}
	deps.Sampler = gas.NewSampler(deps.Sensors, filepath.Join(root, "readings"))
	deps.Records = gas.NewRecordStore(filepath.Join(root, "records"))
	status := gas.NewStatusService(deps.Sensors, deps.Records)
	if deps.Rules, err = gas.NewRuleService(filepath.Join(root, "rules")); err != nil {
		return deps, err
	}

	if deps.Gates, err = gate.NewRegistry(filepath.Join(root, "gates")); err != nil {
		return deps, err
	}
	gateCursor, err := gate.NewCursorService(filepath.Join(root, "gate-cursor"))
	if err != nil {
		return deps, err
	}
	deps.Uploader = gate.NewUploader(deps.Acks, gateCursor)

	if deps.SirenDevices, err = siren.NewDeviceRegistry(filepath.Join(root, "siren-devices")); err != nil {
		return deps, err
	}
	deps.Sirens = siren.NewService(filepath.Join(root, "siren-log"), deps.SirenDevices)
	alarms, err := alarm.NewRegistry(filepath.Join(root, "alarms"))
	if err != nil {
		return deps, err
	}
	deps.AlarmService = alarm.NewService(alarms, deps.Sirens)
	deps.Checker = alarm.NewChecker(deps.Sensors, status, deps.Rules, alarms, deps.AlarmService)

	if deps.Windows, err = report.NewWindowService(filepath.Join(root, "windows"), filepath.Join(root, "summaries")); err != nil {
		return deps, err
	}
	if deps.Reports, err = report.NewReportRegistry(filepath.Join(root, "reports")); err != nil {
		return deps, err
	}
	deps.Files = report.NewFileWriter(filepath.Join(root, "report-files"))
	deps.Summaries = deps.Windows.Summarizer()
	deps.Builder = report.NewBuilder(deps.Reports, deps.Files, deps.Windows)
	return deps, nil
}

// seedDemoData fills the platform with one namespace, one mining area, gas
// and dust sensors, personnel, a gate, siren devices, rules and quotas so the
// console pages and API have live content on first launch.
func seedDemoData(deps console.Deps) {
	ns1, err := deps.NS.Create("NS-1", "一号井")
	if err != nil {
		log.Printf("seed namespace: %v", err)
		return
	}
	m1, err := deps.Mines.Create(ns1.ID, "M-2", "二采区", 80)
	if err != nil {
		log.Printf("seed mine: %v", err)
		return
	}
	point, err := deps.Monitors.Create(m1.ID, "P-GAS-1", gas.KindGas, "二采区北翼")
	if err != nil {
		log.Printf("seed monitor point: %v", err)
		return
	}
	if _, err := deps.Sensors.Create(m1.ID, point.ID, "S-GAS-1", gas.KindGas, "%"); err != nil {
		log.Printf("seed gas sensor: %v", err)
		return
	}
	if _, err := deps.Sensors.Create(m1.ID, point.ID, "S-DUST-1", gas.KindDust, "mg/m3"); err != nil {
		log.Printf("seed dust sensor: %v", err)
		return
	}
	if _, err := deps.Rules.Publish(m1.ID, gas.KindGas, 1.0); err != nil {
		log.Printf("seed gas rule: %v", err)
		return
	}
	if _, err := deps.Rules.Publish(m1.ID, gas.KindDust, 4.0); err != nil {
		log.Printf("seed dust rule: %v", err)
		return
	}
	if _, err := deps.Persons.Create(m1.ID, "张建国", "BG-001"); err != nil {
		log.Printf("seed person: %v", err)
		return
	}
	if _, err := deps.Persons.Create(m1.ID, "李卫东", "BG-002"); err != nil {
		log.Printf("seed person: %v", err)
		return
	}
	if err := deps.Quotas.SetCapacity(m1.ID, 80); err != nil {
		log.Printf("seed quota: %v", err)
		return
	}
	if _, err := deps.Gates.Create(m1.ID, "G-1", "main"); err != nil {
		log.Printf("seed gate: %v", err)
		return
	}
	if _, err := deps.SirenDevices.Create(m1.ID, "SD-1"); err != nil {
		log.Printf("seed siren device: %v", err)
		return
	}
}
