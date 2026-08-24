package console

import (
	"net/http"
	"strings"
)

type page struct {
	Title   string
	Heading string
	Body    string
}

var pages = map[string]page{
	"areas": {
		Title:   "采区控制台",
		Heading: "采区与监测点",
		Body:    pageAreas,
	},
	"personnel": {
		Title:   "人员控制台",
		Heading: "人员定位与进出井",
		Body:    pagePersonnel,
	},
	"alarms": {
		Title:   "报警控制台",
		Heading: "超限报警与声光联动",
		Body:    pageAlarms,
	},
	"audit": {
		Title:   "审计控制台",
		Heading: "全链路事件审计",
		Body:    pageAudit,
	},
}

func renderPage(name string) string {
	p, ok := pages[name]
	if !ok {
		p = page{Title: "MineSentry", Heading: "矿山安全与环境监测平台"}
	}
	return pageLayout(p.Title, p.Heading, p.Body)
}

func pageLayout(title, heading, body string) string {
	return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + title + ` · MineSentry</title>
<link rel="stylesheet" href="/assets/style.css">
</head>
<body>
<header class="topbar">
  <span class="brand">MineSentry 矿山安全与环境监测平台</span>
  <nav>
    <a href="/areas">采区</a>
    <a href="/personnel">人员</a>
    <a href="/alarms">报警</a>
    <a href="/audit">审计</a>
  </nav>
</header>
<main>
  <h1>` + heading + `</h1>
  ` + body + `
</main>
<script src="/assets/app.js"></script>
</body>
</html>`
}

// handleIndex redirects the console root to the areas page.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/areas", http.StatusFound)
}

func (s *Server) handleAreasPage(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "areas")
}

func (s *Server) handlePersonnelPage(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "personnel")
}

func (s *Server) handleAlarmsPage(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "alarms")
}

func (s *Server) handleAuditPage(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "audit")
}

func servePage(w http.ResponseWriter, name string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = strings.NewReader(renderPage(name)).WriteTo(w)
}
