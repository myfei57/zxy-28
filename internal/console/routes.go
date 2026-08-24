package console

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) routes() {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)

	r.Get("/", s.handleIndex)
	r.Get("/areas", s.handleAreasPage)
	r.Get("/personnel", s.handlePersonnelPage)
	r.Get("/alarms", s.handleAlarmsPage)
	r.Get("/audit", s.handleAuditPage)
	r.Get("/assets/style.css", s.handleStyle)
	r.Get("/assets/app.js", s.handleAppJS)

	r.Route("/api", func(api chi.Router) {
		api.Get("/health", s.handleHealth)
		api.Get("/summary", s.handleSummary)

		api.Get("/namespaces", s.handleListNamespaces)
		api.Post("/namespaces", s.handleCreateNamespace)
		api.Get("/mines", s.handleListMines)
		api.Post("/mines", s.handleCreateMine)
		api.Post("/mines/{mineID}/suspend", s.handleSuspendMine)
		api.Post("/mines/{mineID}/activate", s.handleActivateMine)
		api.Get("/monitors", s.handleListMonitors)
		api.Post("/monitors", s.handleCreateMonitor)

		api.Get("/persons", s.handleListPersons)
		api.Post("/persons", s.handleCreatePerson)
		api.Post("/persons/{personID}/enter", s.handleEnterMine)
		api.Post("/persons/{personID}/exit", s.handleExitMine)
		api.Post("/persons/{personID}/locate", s.handleLocatePerson)
		api.Get("/locations", s.handleListLocations)
		api.Get("/cursors", s.handleListCursors)

		api.Get("/sensors", s.handleListSensors)
		api.Post("/sensors", s.handleCreateSensor)
		api.Post("/sensors/{sensorID}/sample", s.handleSampleSensor)
		api.Get("/exceeds", s.handleListExceeds)
		api.Get("/readings", s.handleListReadings)
		api.Get("/rules", s.handleListRules)
		api.Post("/rules", s.handlePublishRule)

		api.Get("/gates", s.handleListGates)
		api.Post("/gates", s.handleCreateGate)
		api.Post("/gates/{gateID}/upload", s.handleGateUpload)
		api.Get("/acks", s.handleListAcks)
		api.Get("/upload-cursor", s.handleUploadCursor)

		api.Get("/alarms", s.handleListAlarms)
		api.Post("/alarms/check", s.handleAlarmCheck)
		api.Post("/alarms/{alarmID}/retry", s.handleAlarmRetry)
		api.Post("/alarms/{alarmID}/confirm", s.handleAlarmConfirm)
		api.Post("/alarms/{alarmID}/close", s.handleAlarmClose)
		api.Get("/sirens", s.handleListSirens)
		api.Get("/siren-devices", s.handleListSirenDevices)
		api.Post("/siren-devices", s.handleCreateSirenDevice)
		api.Post("/siren-devices/{deviceID}/toggle", s.handleToggleSirenDevice)

		api.Get("/reports", s.handleListReports)
		api.Post("/reports/build", s.handleBuildReport)
		api.Get("/reports/{reportID}/file", s.handleReportFile)
		api.Get("/windows", s.handleListWindows)
		api.Post("/windows/{mineID}/{kind}/{shift}/close", s.handleCloseWindow)

		api.Get("/quota", s.handleListQuota)
		api.Post("/quota/{mineID}/capacity", s.handleSetCapacity)
		api.Get("/audit", s.handleListAudit)
		api.Post("/storage/quota", s.handleSetStorageQuota)
	})

	s.router = r
}
