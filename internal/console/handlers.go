package console

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"minesentry/internal/audit"
	"minesentry/internal/gas"
	"minesentry/internal/mine"
	"minesentry/internal/report"
)

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleSummary(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{
		"namespaces":   s.deps.NS.Count(),
		"mines":        s.deps.Mines.Count(),
		"monitors":     s.deps.Monitors.Count(),
		"persons":      s.deps.Persons.Count(),
		"underground":  s.deps.States.CountUnderground(),
		"sensors":      s.deps.Sensors.Count(),
		"readings":     s.deps.Sampler.Count(),
		"gates":        s.deps.Gates.Count(),
		"devices":      s.deps.SirenDevices.Count(),
		"alarms":       s.deps.AlarmService.Count(),
		"windows":      s.deps.Windows.Count(),
		"reports":      s.deps.Reports.Count(),
		"quota_rows":   s.deps.Quotas.Count(),
		"exceeds":      s.deps.Records.Count(),
		"locations":    s.deps.Appender.Count(),
		"acks":         s.deps.Acks.Count(),
		"audit_events": len(s.deps.Audit.List()),
	})
}

func (s *Server) handleListNamespaces(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, s.deps.NS.List())
}

func (s *Server) handleCreateNamespace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	namespace, err := s.deps.NS.Create(req.Code, req.Name)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, namespace)
}

func (s *Server) handleListMines(w http.ResponseWriter, r *http.Request) {
	namespaceID := r.URL.Query().Get("namespace_id")
	if namespaceID == "" {
		s.writeJSON(w, http.StatusOK, s.deps.Mines.List())
		return
	}
	s.writeJSON(w, http.StatusOK, s.deps.Mines.ListByNamespace(namespaceID))
}

func (s *Server) handleCreateMine(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NamespaceID string `json:"namespace_id"`
		Code        string `json:"code"`
		Name        string `json:"name"`
		Capacity    int    `json:"capacity"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	m, err := s.deps.Mines.Create(req.NamespaceID, req.Code, req.Name, req.Capacity)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, m)
}

func (s *Server) handleSuspendMine(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Mines.SetStatus(chi.URLParam(r, "mineID"), mine.StatusSuspended); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"status": mine.StatusSuspended})
}

func (s *Server) handleActivateMine(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Mines.SetStatus(chi.URLParam(r, "mineID"), mine.StatusActive); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"status": mine.StatusActive})
}

func (s *Server) handleListMonitors(w http.ResponseWriter, r *http.Request) {
	mineID := r.URL.Query().Get("mine_id")
	if mineID == "" {
		s.writeJSON(w, http.StatusOK, s.deps.Monitors.All())
		return
	}
	s.writeJSON(w, http.StatusOK, s.deps.Monitors.List(mineID))
}

func (s *Server) handleCreateMonitor(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MineID   string `json:"mine_id"`
		Code     string `json:"code"`
		Kind     string `json:"kind"`
		Location string `json:"location"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	point, err := s.deps.Monitors.Create(req.MineID, req.Code, req.Kind, req.Location)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, point)
}

func (s *Server) handleCreatePerson(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MineID  string `json:"mine_id"`
		Name    string `json:"name"`
		BadgeNo string `json:"badge_no"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	person, err := s.deps.Persons.Create(req.MineID, req.Name, req.BadgeNo)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, person)
}

func (s *Server) handleEnterMine(w http.ResponseWriter, r *http.Request) {
	at := s.now()
	loc, err := s.deps.Appender.AppendEntry(chi.URLParam(r, "personID"), at)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, loc)
}

func (s *Server) handleExitMine(w http.ResponseWriter, r *http.Request) {
	at := s.now()
	loc, err := s.deps.Exits.Exit(chi.URLParam(r, "personID"), at)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusOK, loc)
}

func (s *Server) handleLocatePerson(w http.ResponseWriter, r *http.Request) {
	var req struct {
		At   *time.Time `json:"at"`
		Zone string     `json:"zone"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	at := s.now()
	if req.At != nil {
		at = req.At.UTC()
	}
	loc, err := s.deps.Appender.Locate(chi.URLParam(r, "personID"), at, req.Zone)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, loc)
}

func (s *Server) handleListLocations(w http.ResponseWriter, r *http.Request) {
	personID := r.URL.Query().Get("person_id")
	s.writeJSON(w, http.StatusOK, s.deps.Appender.List(personID))
}

func (s *Server) handleListCursors(w http.ResponseWriter, r *http.Request) {
	personID := r.URL.Query().Get("person_id")
	cursor, err := s.deps.Cursors.Current(personID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"person_id": personID, "cursor": cursor})
}

func (s *Server) handleListSensors(w http.ResponseWriter, r *http.Request) {
	mineID := r.URL.Query().Get("mine_id")
	if mineID == "" {
		s.writeJSON(w, http.StatusOK, s.deps.Sensors.All())
		return
	}
	s.writeJSON(w, http.StatusOK, s.deps.Sensors.List(mineID))
}

func (s *Server) handleCreateSensor(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MineID  string `json:"mine_id"`
		PointID string `json:"point_id"`
		Code    string `json:"code"`
		Kind    string `json:"kind"`
		Unit    string `json:"unit"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	sensor, err := s.deps.Sensors.Create(req.MineID, req.PointID, req.Code, req.Kind, req.Unit)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, sensor)
}

func (s *Server) handleSampleSensor(w http.ResponseWriter, r *http.Request) {
	var req struct {
		At    *time.Time `json:"at"`
		Value float64    `json:"value"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	sensorID := chi.URLParam(r, "sensorID")
	sensor, ok := s.deps.Sensors.Get(sensorID)
	if !ok {
		s.writeError(w, http.StatusNotFound, gas.ErrSensorNotFound)
		return
	}
	at := s.now()
	if req.At != nil {
		at = req.At.UTC()
	}
	reading, err := s.deps.Sampler.Sample(sensorID, at, req.Value)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	shift := report.ShiftName(at)
	exceed := false
	if rule, ok := s.deps.Rules.Current(sensor.MineID, sensor.Kind); ok {
		exceed = req.Value > rule.Threshold
	}
	if _, err := s.deps.Windows.Record(sensor.MineID, sensor.Kind, shift, at, req.Value, exceed); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	if err := s.deps.Audit.Record(audit.KindSample, sensorID, true,
		fmt.Sprintf("value=%.3f shift=%s", req.Value, shift)); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, reading)
}

func (s *Server) handleListExceeds(w http.ResponseWriter, r *http.Request) {
	sensorID := r.URL.Query().Get("sensor_id")
	s.writeJSON(w, http.StatusOK, s.deps.Records.List(sensorID))
}

func (s *Server) handleListReadings(w http.ResponseWriter, r *http.Request) {
	sensorID := r.URL.Query().Get("sensor_id")
	s.writeJSON(w, http.StatusOK, s.deps.Sampler.Readings(sensorID))
}

func (s *Server) handleListRules(w http.ResponseWriter, r *http.Request) {
	mineID := r.URL.Query().Get("mine_id")
	if mineID == "" {
		s.writeJSON(w, http.StatusOK, s.deps.Rules.All())
		return
	}
	s.writeJSON(w, http.StatusOK, s.deps.Rules.List(mineID))
}

func (s *Server) handlePublishRule(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MineID    string  `json:"mine_id"`
		Kind      string  `json:"kind"`
		Threshold float64 `json:"threshold"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	rule, err := s.deps.Rules.Publish(req.MineID, req.Kind, req.Threshold)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	if err := s.deps.Audit.Record(audit.KindRule, rule.ID, true,
		fmt.Sprintf("kind=%s threshold=%.3f version=%d", req.Kind, req.Threshold, rule.Version)); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, rule)
}

func (s *Server) handleListGates(w http.ResponseWriter, r *http.Request) {
	mineID := r.URL.Query().Get("mine_id")
	if mineID == "" {
		s.writeJSON(w, http.StatusOK, s.deps.Gates.All())
		return
	}
	s.writeJSON(w, http.StatusOK, s.deps.Gates.List(mineID))
}

func (s *Server) handleCreateGate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MineID    string `json:"mine_id"`
		Code      string `json:"code"`
		Direction string `json:"direction"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	gate, err := s.deps.Gates.Create(req.MineID, req.Code, req.Direction)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, gate)
}

func (s *Server) handleGateUpload(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Seq int        `json:"seq"`
		At  *time.Time `json:"at"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	at := s.now()
	if req.At != nil {
		at = req.At.UTC()
	}
	ack, err := s.deps.Uploader.Upload(chi.URLParam(r, "gateID"), req.Seq, at)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	if err := s.deps.Audit.Record(audit.KindUpload, ack.ID, true,
		fmt.Sprintf("gate=%s seq=%d", ack.GateID, ack.Seq)); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, ack)
}

func (s *Server) handleListAcks(w http.ResponseWriter, r *http.Request) {
	gateID := r.URL.Query().Get("gate_id")
	s.writeJSON(w, http.StatusOK, s.deps.Acks.List(gateID))
}

func (s *Server) handleUploadCursor(w http.ResponseWriter, r *http.Request) {
	gateID := r.URL.Query().Get("gate_id")
	cursor, err := s.deps.Uploader.Cursor(gateID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"gate_id": gateID, "cursor": cursor})
}

func (s *Server) handleListAlarms(w http.ResponseWriter, r *http.Request) {
	mineID := r.URL.Query().Get("mine_id")
	if mineID == "" {
		s.writeJSON(w, http.StatusOK, s.deps.AlarmService.All())
		return
	}
	s.writeJSON(w, http.StatusOK, s.deps.AlarmService.List(mineID))
}

func (s *Server) handleAlarmCheck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SensorID string     `json:"sensor_id"`
		Seq      int        `json:"seq"`
		At       *time.Time `json:"at"`
		Value    float64    `json:"value"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	sensor, ok := s.deps.Sensors.Get(req.SensorID)
	if !ok {
		s.writeError(w, http.StatusNotFound, gas.ErrSensorNotFound)
		return
	}
	at := s.now()
	if req.At != nil {
		at = req.At.UTC()
	}
	reading := gas.Reading{Seq: req.Seq, At: at, Value: req.Value, Unit: sensor.Unit}
	alarm, err := s.deps.Checker.Check(req.SensorID, reading)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	if alarm != nil {
		if err := s.deps.Audit.Record(audit.KindAlarm, alarm.ID, true,
			fmt.Sprintf("sensor=%s value=%.3f threshold=%.3f", req.SensorID, req.Value, alarm.Threshold)); err != nil {
			s.writeError(w, http.StatusConflict, err)
			return
		}
	}
	s.writeJSON(w, http.StatusOK, alarm)
}

func (s *Server) handleAlarmRetry(w http.ResponseWriter, r *http.Request) {
	alarmID := chi.URLParam(r, "alarmID")
	if err := s.deps.AlarmService.Retry(alarmID); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{
		"alarm_id":    alarmID,
		"siren_count": s.deps.AlarmService.SirenCount(alarmID),
	})
}

func (s *Server) handleAlarmConfirm(w http.ResponseWriter, r *http.Request) {
	alarmID := chi.URLParam(r, "alarmID")
	if err := s.deps.AlarmService.Confirm(alarmID); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	if err := s.deps.Audit.Record(audit.KindAlarm, alarmID, true, "confirmed"); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"alarm_id": alarmID, "status": "confirmed"})
}

func (s *Server) handleAlarmClose(w http.ResponseWriter, r *http.Request) {
	alarmID := chi.URLParam(r, "alarmID")
	if err := s.deps.AlarmService.Close(alarmID); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"alarm_id": alarmID, "status": "closed"})
}

func (s *Server) handleListSirens(w http.ResponseWriter, r *http.Request) {
	alarmID := r.URL.Query().Get("alarm_id")
	s.writeJSON(w, http.StatusOK, s.deps.Sirens.List(alarmID))
}

func (s *Server) handleListSirenDevices(w http.ResponseWriter, r *http.Request) {
	mineID := r.URL.Query().Get("mine_id")
	if mineID == "" {
		s.writeJSON(w, http.StatusOK, s.deps.SirenDevices.All())
		return
	}
	s.writeJSON(w, http.StatusOK, s.deps.SirenDevices.List(mineID))
}

func (s *Server) handleCreateSirenDevice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MineID string `json:"mine_id"`
		Code   string `json:"code"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	device, err := s.deps.SirenDevices.Create(req.MineID, req.Code)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, device)
}

func (s *Server) handleToggleSirenDevice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	deviceID := chi.URLParam(r, "deviceID")
	if err := s.deps.SirenDevices.SetEnabled(deviceID, req.Enabled); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"device_id": deviceID, "enabled": req.Enabled})
}

func (s *Server) handleListReports(w http.ResponseWriter, r *http.Request) {
	mineID := r.URL.Query().Get("mine_id")
	if mineID == "" {
		s.writeJSON(w, http.StatusOK, s.deps.Reports.All())
		return
	}
	s.writeJSON(w, http.StatusOK, s.deps.Reports.List(mineID))
}

func (s *Server) handleBuildReport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MineID string     `json:"mine_id"`
		Shift  string     `json:"shift"`
		At     *time.Time `json:"at"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	at := s.now()
	if req.At != nil {
		at = req.At.UTC()
	}
	rep, err := s.deps.Builder.Build(req.MineID, req.Shift, at)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	if err := s.deps.Audit.Record(audit.KindReport, rep.ID, true,
		fmt.Sprintf("mine=%s shift=%s", rep.MineID, rep.Shift)); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, rep)
}

func (s *Server) handleReportFile(w http.ResponseWriter, r *http.Request) {
	reportID := chi.URLParam(r, "reportID")
	rep, ok := s.deps.Reports.Get(reportID)
	if !ok {
		s.writeError(w, http.StatusNotFound, report.ErrReportNotFound)
		return
	}
	content, err := s.deps.Files.Read(rep.FilePath)
	if err != nil {
		s.writeError(w, http.StatusNotFound, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(content))
}

func (s *Server) handleListWindows(w http.ResponseWriter, r *http.Request) {
	mineID := r.URL.Query().Get("mine_id")
	shift := r.URL.Query().Get("shift")
	s.writeJSON(w, http.StatusOK, s.deps.Windows.List(mineID, shift))
}

func (s *Server) handleCloseWindow(w http.ResponseWriter, r *http.Request) {
	var req struct {
		At *time.Time `json:"at"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	at := s.now()
	if req.At != nil {
		at = req.At.UTC()
	}
	window, err := s.deps.Windows.Close(
		chi.URLParam(r, "mineID"),
		chi.URLParam(r, "kind"),
		chi.URLParam(r, "shift"),
		at,
	)
	if err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusOK, window)
}

func (s *Server) handleListQuota(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, s.deps.Quotas.List())
}

func (s *Server) handleSetCapacity(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Capacity int `json:"capacity"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	mineID := chi.URLParam(r, "mineID")
	if err := s.deps.Quotas.SetCapacity(mineID, req.Capacity); err != nil {
		s.writeError(w, http.StatusConflict, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"mine_id": mineID, "capacity": req.Capacity})
}

func (s *Server) handleListAudit(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	ref := r.URL.Query().Get("ref")
	switch {
	case kind != "":
		s.writeJSON(w, http.StatusOK, s.deps.Audit.ListByKind(kind))
	case ref != "":
		s.writeJSON(w, http.StatusOK, s.deps.Audit.ListByRef(ref))
	default:
		s.writeJSON(w, http.StatusOK, s.deps.Audit.List())
	}
}

func (s *Server) handleSetStorageQuota(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Target string `json:"target"`
		Quota  int    `json:"quota"`
	}
	if err := s.readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	switch strings.ToLower(req.Target) {
	case "gas-records":
		s.deps.Records.SetQuota(req.Quota)
	case "locations":
		s.deps.Appender.SetQuota(req.Quota)
	case "report-files":
		s.deps.Files.SetQuota(req.Quota)
	case "summary-files":
		s.deps.Summaries.SetQuota(req.Quota)
	case "acks":
		s.deps.Acks.SetQuota(req.Quota)
	case "audit":
		s.deps.Audit.SetQuota(req.Quota)
	default:
		s.writeError(w, http.StatusBadRequest, errors.New("unknown storage target"))
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"target": req.Target, "quota": req.Quota})
}
