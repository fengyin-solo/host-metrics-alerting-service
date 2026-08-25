# System Monitor (sysmon)

主机系统监控服务，纯 Go 标准库实现（net/http + stdlib），零第三方依赖。

## 运行说明

```bash
# 构建
cd origin
go build ./...

# 运行（默认监听 :8080）
go run cmd/server/main.go

# 指定端口
PORT=9090 go run cmd/server/main.go

# 测试
go test ./...
go vet ./...
```

## API 列表

### 主机 (Host)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/hosts | 创建主机 |
| GET  | /api/hosts | 列主机（支持 ?status=&os=&keyword=&page=&size=） |
| GET  | /api/hosts/{id} | 获取主机 |
| PUT  | /api/hosts/{id} | 更新主机（含状态机校验） |
| DELETE | /api/hosts/{id} | 删除主机 |

### 指标 (Metric)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/metrics | 创建指标（外键校验主机） |
| GET  | /api/metrics | 列指标（支持 ?host_id=&name=&type=&page=&size=） |
| GET  | /api/metrics/{id} | 获取指标 |
| PUT  | /api/metrics/{id} | 更新指标 |
| DELETE | /api/metrics/{id} | 删除指标 |

### 采集样本 (Sample)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/samples | 上报样本（落库时触发阈值判定并生成告警） |
| POST | /api/samples/batch | 批量上报样本 |
| GET  | /api/samples | 列样本（支持 ?host_id=&metric_id=&page=&size=） |
| GET  | /api/samples/{id} | 获取样本 |
| DELETE | /api/samples/{id} | 删除样本 |

### 阈值规则 (Threshold)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/thresholds | 创建阈值规则（外键校验主机+指标） |
| GET  | /api/thresholds | 列阈值（支持 ?host_id=&metric_id=&enabled=&page=&size=） |
| GET  | /api/thresholds/{id} | 获取阈值 |
| PUT  | /api/thresholds/{id} | 更新阈值 |
| DELETE | /api/thresholds/{id} | 删除阈值 |

### 告警 (Alert)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/alerts | 创建告警 |
| GET  | /api/alerts | 列告警（支持 ?status=&severity=&host_id=&page=&size=） |
| GET  | /api/alerts/{id} | 获取告警 |
| PUT  | /api/alerts/{id} | 更新告警（含状态机校验：firing→resolved） |
| POST | /api/alerts/batch-resolve | 批量解决告警（Body: { "ids": [...] }） |
| DELETE | /api/alerts/{id} | 删除告警 |

### 采集器 (Collector)

| 方法 | 路径 | 说明 |
|------|------|
| POST | /api/collectors | 创建采集器（外键校验主机） |
| GET  | /api/collectors | 列采集器（支持 ?host_id=&enabled=&page=&size=） |
| GET  | /api/collectors/{id} | 获取采集器 |
| PUT  | /api/collectors/{id} | 更新采集器 |
| POST | /api/collectors/batch-toggle | 批量启停（Body: { "ids": [...], "enabled": true/false }） |
| DELETE | /api/collectors/{id} | 删除采集器 |

### 统计

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/stats/overview | 概览统计：主机按状态分组、告警按严重级/状态分组、样本总数、Top 主机 |
