# New-API 令牌分组延迟监控仪表板

一个美观的监控仪表板，用于展示 New-API 项目中特定令牌分组的模型平均首字延迟（FRT - First Response Time）。

## 功能特性

- ✅ 实时监控两个令牌分组：`claude-code-慢速` 和 `claude-code-高速`
- ✅ 显示每个模型的平均、最小、最大延迟和调用次数
- ✅ 历史趋势图（可选择模型查看 24 小时趋势）
- ✅ 美观的卡片式布局，配色风格与 New-API 保持一致
- ✅ 支持 Light/Dark 主题切换
- ✅ 自动刷新（每 1 分钟更新数据）
- ✅ Docker 一键部署
- ✅ 响应式设计（支持移动端）

## 技术栈

### 后端
- Go 1.21+
- Gin Web Framework
- SQLite（历史数据存储）

### 前端
- React 18
- Semi UI（字节跳动 UI 组件库）
- Tailwind CSS
- VChart（数据可视化）
- Vite（构建工具）

## 快速开始

### 1. 配置环境变量

```bash
cp .env.example .env
# 编辑 .env 文件，填入你的 New-API 配置
```

### 2. 使用 Docker Compose 部署

```bash
docker-compose up -d
```

### 3. 访问仪表板

打开浏览器访问：`http://localhost:8080`

## 配置说明

### 必需配置

- `NEW_API_URL`: New-API 服务的访问地址（如 `https://api.yourdomain.com`）
- `NEW_API_ADMIN_USERNAME`: 管理员用户名
- `NEW_API_ADMIN_PASSWORD`: 管理员密码

### 可选配置

- `CACHE_REFRESH_INTERVAL`: 缓存刷新间隔（秒），默认 60
- `STATS_TIME_RANGE`: 统计时间范围（小时），默认 24
- `SERVER_PORT`: 服务器端口，默认 8080
- `HISTORY_RETENTION`: 历史数据保留天数，默认 7
- `TARGET_GROUPS`: 监控的令牌分组（逗号分隔）

## 手动构建

### 构建前端

```bash
cd frontend
npm install
npm run build
```

### 构建后端

```bash
go build -o dashboard main.go
```

### 运行

```bash
./dashboard
```

## 项目结构

```
├── backend/
│   ├── config/      # 配置管理
│   ├── client/      # New-API HTTP 客户端
│   ├── service/     # 统计计算服务
│   ├── handler/     # HTTP 处理器
│   ├── model/       # 数据模型
│   ├── cache/       # 缓存管理
│   └── storage/     # SQLite 存储
├── frontend/        # React 前端项目
├── data/            # SQLite 数据库目录
├── logs/            # 日志目录
├── main.go          # 应用入口
├── Dockerfile       # Docker 镜像构建文件
└── docker-compose.yml
```

## API 文档

### 获取分组统计

```http
GET /api/stats/group/:name
```

响应示例：
```json
{
  "success": true,
  "data": {
    "group_name": "claude-code-慢速",
    "models": [
      {
        "model_name": "claude-3-5-sonnet-20241022",
        "avg_latency_ms": 486.5,
        "min_latency_ms": 320.0,
        "max_latency_ms": 850.0,
        "total_calls": 1523,
        "last_updated": "2025-11-28T10:30:00Z"
      }
    ],
    "stats_time_range": "24h",
    "last_updated": "2025-11-28T10:30:00Z"
  }
}
```

### 获取模型历史趋势

```http
GET /api/trend/:group/:model?hours=24
```

## License

MIT
