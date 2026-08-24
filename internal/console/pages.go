package console

const pageAreas = `
<section class="panel">
  <div class="toolbar">
    <input id="area-code" placeholder="采区编码">
    <input id="area-name" placeholder="采区名称">
    <button onclick="registerArea()">注册采区</button>
    <button onclick="loadSummary()">刷新概览</button>
  </div>
  <div id="overview" class="cards"></div>
  <table id="areas">
    <thead><tr><th>编码</th><th>名称</th><th>状态</th><th>容量</th><th>操作</th></tr></thead>
    <tbody></tbody>
  </table>
</section>`

const pagePersonnel = `
<section class="panel">
  <div class="toolbar">
    <input id="person-badge" placeholder="胸牌号">
    <input id="person-name" placeholder="姓名">
    <button onclick="registerPerson()">登记人员</button>
    <button onclick="loadPersons()">刷新</button>
  </div>
  <table id="persons">
    <thead><tr><th>胸牌</th><th>姓名</th><th>状态</th><th>游标</th><th>操作</th></tr></thead>
    <tbody></tbody>
  </table>
</section>`

const pageAlarms = `
<section class="panel">
  <div class="toolbar">
    <input id="alarm-sensor" placeholder="传感器 ID">
    <input id="alarm-value" placeholder="浓度值">
    <button onclick="evaluateAlarm()">判定读数</button>
    <button onclick="loadAlarms()">刷新</button>
  </div>
  <table id="alarms">
    <thead><tr><th>时间</th><th>传感器</th><th>数值</th><th>阈值</th><th>状态</th><th>声光次数</th><th>操作</th></tr></thead>
    <tbody></tbody>
  </table>
</section>`

const pageAudit = `
<section class="panel">
  <div class="toolbar">
    <button onclick="loadAudit()">刷新审计</button>
  </div>
  <table id="audit">
    <thead><tr><th>时间</th><th>类型</th><th>引用</th><th>结果</th><th>详情</th></tr></thead>
    <tbody></tbody>
  </table>
</section>`
