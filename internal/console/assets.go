package console

import (
	"net/http"
	"strings"
)

const styleCSS = `
* { box-sizing: border-box; }
body { margin: 0; font-family: "Microsoft YaHei", system-ui, sans-serif; background: #f2f4f7; color: #1f2933; }
.topbar { display: flex; align-items: center; justify-content: space-between; padding: 0 24px; height: 56px; background: #0b3d5c; color: #fff; }
.topbar .brand { font-weight: 700; }
.topbar nav a { color: #cfe8f5; text-decoration: none; margin-left: 18px; }
.topbar nav a:hover { color: #fff; }
main { max-width: 1100px; margin: 24px auto; padding: 0 16px; }
h1 { font-size: 20px; }
.panel { background: #fff; border: 1px solid #d9dee5; border-radius: 8px; padding: 16px; }
.toolbar { display: flex; gap: 8px; margin-bottom: 14px; flex-wrap: wrap; }
.toolbar input { padding: 6px 10px; border: 1px solid #c3cad3; border-radius: 4px; }
button { padding: 6px 14px; border: 0; border-radius: 4px; background: #0b6e4f; color: #fff; cursor: pointer; }
button:hover { background: #09563e; }
table { width: 100%; border-collapse: collapse; font-size: 14px; }
th, td { text-align: left; padding: 8px 10px; border-bottom: 1px solid #e4e8ee; }
th { background: #eef2f6; }
.cards { display: flex; gap: 12px; flex-wrap: wrap; margin-bottom: 14px; }
.card { border: 1px solid #d9dee5; border-radius: 6px; padding: 10px 14px; background: #f8fafc; }
.card b { display: block; font-size: 22px; }
.state-underground { color: #b33700; font-weight: 700; }
.state-surface { color: #0b6e4f; font-weight: 700; }
.mono { font-family: Consolas, monospace; }
`

const appJS = `
async function api(path, options) {
  const res = await fetch(path, options);
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || res.statusText);
  }
  return res.json();
}
async function post(path, body) {
  return api(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body || {}) });
}
async function loadSummary() {
  const s = await api("/api/summary");
  const cards = document.getElementById("overview");
  cards.innerHTML = "";
  for (const [key, value] of Object.entries(s)) {
    const div = document.createElement("div");
    div.className = "card";
    div.innerHTML = "<b>" + value + "</b><span>" + key + "</span>";
    cards.appendChild(div);
  }
}
async function loadAreas() {
  const rows = await api("/api/mines");
  const tbody = document.querySelector("#areas tbody");
  tbody.innerHTML = "";
  for (const mine of rows) {
    const tr = document.createElement("tr");
    tr.innerHTML = "<td>" + mine.code + "</td><td>" + mine.name + "</td><td>" + mine.status + "</td><td>" + mine.capacity + "</td>" +
      "<td><button onclick=\"toggleArea('" + mine.id + "')\">切换状态</button></td>";
    tbody.appendChild(tr);
  }
}
async function registerArea() {
  const namespaces = await api("/api/namespaces");
  const namespaceID = namespaces.length ? namespaces[0].id : "";
  await post("/api/mines", { namespace_id: namespaceID, code: document.getElementById("area-code").value, name: document.getElementById("area-name").value, capacity: 80 });
  await loadAreas();
}
async function toggleArea(id) {
  await post("/api/mines/" + id + "/suspend", {});
  await loadAreas();
}
async function loadPersons() {
  const rows = await api("/api/persons");
  const tbody = document.querySelector("#persons tbody");
  tbody.innerHTML = "";
  for (const row of rows) {
    const tr = document.createElement("tr");
    const cls = row.state === "underground" ? "state-underground" : "state-surface";
    tr.innerHTML = "<td>" + row.person.badge_no + "</td><td>" + row.person.name + "</td><td class=\"" + cls + "\">" + row.state + "</td>" +
      "<td>" + row.person.id + "</td>" +
      "<td><button onclick=\"enterPerson('" + row.person.id + "')\">入井</button> " +
      "<button onclick=\"exitPerson('" + row.person.id + "')\">出井</button></td>";
    tbody.appendChild(tr);
  }
}
async function registerPerson() {
  const mines = await api("/api/mines");
  const mineID = mines.length ? mines[0].id : "";
  await post("/api/persons", { mine_id: mineID, name: document.getElementById("person-name").value, badge_no: document.getElementById("person-badge").value });
  await loadPersons();
}
async function enterPerson(id) { await post("/api/persons/" + id + "/enter", {}); await loadPersons(); }
async function exitPerson(id) { await post("/api/persons/" + id + "/exit", {}); await loadPersons(); }
async function loadAlarms() {
  const rows = await api("/api/alarms");
  const tbody = document.querySelector("#alarms tbody");
  tbody.innerHTML = "";
  for (const alarm of rows) {
    const tr = document.createElement("tr");
    tr.innerHTML = "<td>" + alarm.at + "</td><td>" + alarm.sensor_id + "</td><td>" + alarm.value + "</td><td>" + alarm.threshold + "</td>" +
      "<td>" + alarm.status + "</td><td>" + alarm.siren_count + "</td>" +
      "<td><button onclick=\"retryAlarm('" + alarm.id + "')\">重试</button> " +
      "<button onclick=\"confirmAlarm('" + alarm.id + "')\">确认</button></td>";
    tbody.appendChild(tr);
  }
}
async function evaluateAlarm() {
  await post("/api/alarms/check", { sensor_id: document.getElementById("alarm-sensor").value, seq: 1, value: Number(document.getElementById("alarm-value").value) });
  await loadAlarms();
}
async function retryAlarm(id) { await post("/api/alarms/" + id + "/retry", {}); await loadAlarms(); }
async function confirmAlarm(id) { await post("/api/alarms/" + id + "/confirm", {}); await loadAlarms(); }
async function loadAudit() {
  const rows = await api("/api/audit");
  const tbody = document.querySelector("#audit tbody");
  tbody.innerHTML = "";
  for (const event of rows) {
    const tr = document.createElement("tr");
    tr.innerHTML = "<td>" + event.at + "</td><td>" + event.kind + "</td><td>" + event.ref_id + "</td><td>" + event.ok + "</td><td>" + event.detail + "</td>";
    tbody.appendChild(tr);
  }
}
window.addEventListener("DOMContentLoaded", async () => {
  if (document.getElementById("areas")) { await loadSummary(); await loadAreas(); }
  if (document.getElementById("persons")) { await loadPersons(); }
  if (document.getElementById("alarms")) { await loadAlarms(); }
  if (document.getElementById("audit")) { await loadAudit(); }
});
`

func (s *Server) handleStyle(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	_, _ = strings.NewReader(styleCSS).WriteTo(w)
}

func (s *Server) handleAppJS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = strings.NewReader(appJS).WriteTo(w)
}
