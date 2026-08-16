# 消防水带压力试验服务

## 项目简介

本服务用于管理消防水带的登记、压力试验记录、有效期、车辆配发与退回检查。系统采用内存存储、标准库 HTTP JSON 接口，并支持可注入时钟，便于测试。

## 功能特性

- 水带登记：录入水带序列号、型号及所属消防站。
- 压力试验记录：记录每次试验的压力值、结果（合格/不合格）、试验人等信息，并自动更新有效期。
- 有效期管理：水带需在有效期内且最近一次试验合格方可配发。
- 车辆配发：同一水带不允许同时配发给两辆车。
- 退回检查：退回时若发现破损，水带锁定为维修状态。
- 维修后门禁：维修完成后必须重新进行压力试验且合格后方可恢复可用。
- 可配发查询：支持查询某消防站当前可配发的水带列表。

## 技术栈

- Go 1.21（language version）
- 标准库 `net/http`
- 内存存储（并发安全）
- 可注入时钟接口

## 目录结构

```
.
├── cmd/server/              # 服务启动入口
├── internal/clock/          # 时钟接口及实现
├── internal/domain/         # 领域模型与错误定义
├── internal/store/          # 存储接口及内存实现
├── internal/service/        # 核心业务逻辑
├── internal/api/            # HTTP 处理器
├── docs/                    # 接口、部署及示例文档
├── go.mod
└── README.md
```

## 快速开始

### 运行服务

```bash
go run ./cmd/server
```

默认监听 `:8080`。

### 运行测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## API 概览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/hoses` | 登记新水带 |
| GET  | `/hoses` | 获取所有水带（可筛选） |
| GET  | `/hoses/{id}` | 获取单个水带详情 |
| POST | `/hoses/{id}/tests` | 记录压力试验 |
| POST | `/hoses/{id}/assign` | 配发水带到车辆 |
| POST | `/hoses/{id}/return` | 退回检查 |
| GET  | `/stations/{stationID}/available-hoses` | 查询某站可配发水带 |

详细接口文档见 [docs/api.md](docs/api.md)。

## 部署与示例

- 部署说明见 [docs/deploy.md](docs/deploy.md)。
- 操作示例见 [docs/examples.md](docs/examples.md)。

## 注意事项

- 本服务使用内存存储，重启后数据丢失，仅用于演示或测试环境。
- 所有时间均为 UTC。
