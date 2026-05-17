# Docker Eye

一个轻量级的 Docker 监控工具，融合 BeSzel 的资源监控图表功能与 Dozzle 的美观 UI 设计。

## 功能特性

- **容器监控**：实时监控 Docker 容器状态、CPU、内存、网络使用情况
- **历史图表**：展示容器资源使用历史数据
- **日志查看**：实时查看容器日志
- **单机器部署**：专注单台物理机的 Docker 监控

## 技术栈

- **后端**：Go + Gin 框架
- **前端**：Vue 3 + TypeScript + Vite
- **图表**：Chart.js / ECharts
- **Docker API**：docker/go-client

## 项目结构

```
docker-eye/
├── server/                 # Go 后端
│   ├── main.go           # 入口文件
│   ├── handlers/        # API 处理器
│   ├── docker/          # Docker API 封装
│   └── router/          # 路由配置
├── web/                  # Vue 前端
│   ├── src/
│   │   ├── components/  # 组件
│   │   ├── views/       # 页面视图
│   │   ├── api/         # API 调用
│   │   └── stores/      # 状态管理
│   └── package.json
├── Dockerfile           # Docker 镜像构建
├── docker-compose.yml   # Docker Compose 配置
└── README.md
```

## 快速开始

### 本地开发

```bash
# 安装依赖
cd web && pnpm install
cd ../server && go mod download

# 启动开发服务器
# 终端1: 启动后端
cd server && go run main.go

# 终端2: 启动前端
cd web && pnpm dev
```

### Docker 部署

```bash
docker-compose up -d
```

访问 http://localhost:3000

## License

MIT