# MineSentry 矿山安全与环境监测平台

矿山安全与环境监测平台：瓦斯/粉尘传感器按周期上报浓度，读数落盘后推进
采样游标；按当前生效阈值判定超限，超限记录落盘后更新监测状态并联动声光
报警；人员经井口闸机进出井，定位数据落盘后推进游标并受入井容量配额约
束；每班生成安全班报，窗口汇总与班报文件落盘后才标记完成；全链路事件
留审计。

## 构建与运行

```bash
go build -mod=vendor ./...
./minesentry -addr :8080 -data ./data
```

打开 http://localhost:8080/areas 使用控制台。

## 数据目录

- `namespaces/` 矿井命名空间
- `mines/` `monitors/` 采区与监测点
- `sensors/` `readings/` `records/` 传感器、读数与超限记录
- `rules/` 阈值规则版本
- `persons/` `locations/` `personnel-state/` `personnel-cursor/` 人员与定位
- `gates/` `gate-cursor/` `ack/` 闸机与上传回执
- `alarms/` `siren-devices/` `siren-log/` 报警与声光联动
- `windows/` `summaries/` `reports/` `report-files/` 班窗口与班报
- `quota/` 入井容量配额
- `audit/` 事件审计日志
