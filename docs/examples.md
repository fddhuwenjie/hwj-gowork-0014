# 使用示例

以下示例使用 `curl` 演示完整流程。

## 1. 登记水带

```bash
curl -X POST http://localhost:8080/hoses \
  -H "Content-Type: application/json" \
  -d '{"serialNumber":"SN-001","model":"65mm","stationId":"station-A"}'
```

响应：
```json
{"id":"hose-1","serialNumber":"SN-001","model":"65mm","stationId":"station-A","status":"untested","manufactureDate":"2024-01-01T00:00:00Z","createdAt":"2024-01-01T00:00:00Z","updatedAt":"2024-01-01T00:00:00Z"}
```

## 2. 记录试验（合格）

```bash
curl -X POST http://localhost:8080/hoses/hose-1/tests \
  -H "Content-Type: application/json" \
  -d '{"pressure":1.6,"result":"pass","testedBy":"李四"}'
```

水带状态变为 `available`，并设置有效期。

## 3. 查询可配发水带

```bash
curl http://localhost:8080/stations/station-A/available-hoses
```

## 4. 配发到车辆

```bash
curl -X POST http://localhost:8080/hoses/hose-1/assign \
  -H "Content-Type: application/json" \
  -d '{"vehicleId":"vehicle-01"}'
```

## 5. 退回检查（破损）

```bash
curl -X POST http://localhost:8080/hoses/hose-1/return \
  -H "Content-Type: application/json" \
  -d '{"vehicleId":"vehicle-01","condition":"damaged","notes":"接口破损"}'
```

水带状态变为 `maintenance`。

## 6. 维修后重新试验

```bash
curl -X POST http://localhost:8080/hoses/hose-1/tests \
  -H "Content-Type: application/json" \
  -d '{"pressure":1.6,"result":"pass","testedBy":"王五"}'
```

水带恢复 `available`，可再次配发。
