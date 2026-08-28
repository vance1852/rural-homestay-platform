# BENZHI_README

这是一个 Go 后端服务，用于承载乡村文旅民宿平台的业务处理、数据管理与稳定运行。

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd /app && GOTOOLCHAIN=local go build ./...

# 启动
cd /app && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd /app && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-rural-homestay-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-rural-homestay-arm64 linux/arm64
docker run -it benzhi-rural-homestay-amd64:latest
docker run -it --platform linux/arm64 benzhi-rural-homestay-arm64:latest
```
