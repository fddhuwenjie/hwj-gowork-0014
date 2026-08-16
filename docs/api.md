# API 接口文档

## 基础信息

- 基础路径：`http://localhost:8080`
- 所有请求/响应均为 JSON 格式（`Content-Type: application/json`）
- 时间字段采用 RFC3339 UTC 格式

## 错误响应格式

```json
{
  "error": "错误描述"
}
```

## 接口列表

### 1. 登记水带

**POST** `/hoses`

请求体：
```json
{
  "serialNumber": "SN-2024-001",
  "model": "65mm-20m",
  "stationId": "station-01"
}
```

响应（201）：
```json
{
  "id": "hose-1",
  "serialNumber": "SN-2024-001",
  "model": "65mm-20m",
  "stationId": "station-01",
  "status": "untested",
  "manufactureDate": "2024-01-01T00:00:00Z",
  "createdAt": "2024-01-01T00:00:00Z",
  "updatedAt": "2024-01-01T00:00:00Z"
}
```

### 2. 获取所有水带

**GET** `/hoses?stationId=station-01&status=available`

查询参数（可选）：
- `stationId`：按消防站过滤
- `status`：按状态过滤，可选值：untested, available, assigned, maintenance, decommissioned

响应（200）：水带对象数组

### 3. 获取单个水带

**GET** `/hoses/{id}`

响应（200）：水带对象

### 4. 记录压力试验

**POST** `/hoses/{id}/tests`

请求体：
```json
{
  "pressure": 1.6,
  "result": "pass",
  "notes": "试验正常",
  "testedBy": "张三"
}
```

`result` 可选值：`pass`（合格）、`fail`（不合格）

合格时水带状态：
- 若原为 `untested` 或 `maintenance`，变为 `available`
- 若原为 `available`，不变

不合格时水带状态变为 `maintenance`，有效期清空。

响应（200）：更新后的水带对象

### 5. 配发水带到车辆

**POST** `/hoses/{id}/assign`

请求体：
```json
{
  "vehicleId": "vehicle-01"
}
```

要求水带状态为 `available`，且未过期且未被其他车辆配发。

响应（200）：更新后的水带对象

### 6. 退回检查

**POST** `/hoses/{id}/return`

请求体：
```json
{
  "vehicleId": "vehicle-01",
  "condition": "damaged",
  "notes": "发现破损"
}
```

`condition` 可选值：`ok`、`damaged`

`damaged`：水带锁定为 `maintenance`，需重新试验。
`ok`：若仍在有效期内，恢复为 `available`；若已过期，则变为 `maintenance` 等待重新试验。

响应（200）：更新后的水带对象

### 7. 查询某消防站可配发水带

**GET** `/stations/{stationID}/available-hoses`

响应（200）：水带对象数组，仅包含状态为 `available`、未过期且未配发的水带。
