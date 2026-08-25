基于 Go 实现的水电站闸门启闭机控制系统项目，一款水利设备控制服务，完成闸门启闭控制、开度监测、启闭力保护与泄洪联锁管理。

# GateHoistControl

GateHoistControl 是水电站泄洪闸门的启闭控制服务。调度按泄洪量目标编排多孔闸门启闭，启闭机执行启闭并监测启闭力，开度遥测实时回传；启闭力超限触发停机保护与告警，泄洪与发电之间通过联锁互斥。控制台页面用于查看闸门状态、下发启闭与泄洪量目标。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/gatehoist -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `GET /healthz` 健康检查
- `GET /api/v1/gates` 查询闸门状态
- `POST /api/v1/gates/open?id=gate1` 开闸
- `POST /api/v1/gates/close?id=gate1` 关闸
- `POST /api/v1/gates/manual?id=gate1&manual=true` 设置手动
- `POST /api/v1/flood/target?target=2` 设置泄洪量目标

## 状态机

- 闸门：closed -> opening -> open -> closing -> closed
- 启闭力：normal -> overload -> tripped -> reset
- 泄洪：idle -> sequencing -> discharging -> idle
