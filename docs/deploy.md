# 部署说明

## 本地运行

1. 确保已安装 Go 1.21+（推荐 1.26.5）。
2. 在项目根目录执行：
   ```bash
   go run ./cmd/server
   ```
3. 服务默认监听 `:8080`，可通过环境变量 `PORT` 修改（需自行实现，当前版本未支持）。

## 构建二进制

```bash
go build -o firehose-server ./cmd/server
```

## Docker 部署

项目已提供 Dockerfile 和构建脚本，支持 linux/amd64 与 linux/arm64 多架构构建。

### 构建 amd64 镜像

```bash
./build_docker.sh
```

### 构建 arm64 镜像

```bash
./build_benzhi_docker.sh
```

运行容器：
```bash
docker run -p 8080:8080 <镜像名>
```

## 无网络离线运行

镜像内已包含二进制和所有依赖，可直接在无网络环境中启动。
