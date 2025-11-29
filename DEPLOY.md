# 快速部署指南

## 前置要求

- Docker 和 Docker Compose
- 访问 New-API 服务器的管理员账号

## 部署步骤

### 1. 配置环境变量

```bash
cd /root/newapi-key-dashboard
cp .env.example .env
```

编辑 `.env` 文件，填入实际配置：

```bash
# 必需配置
NEW_API_URL=https://your-new-api-domain.com
NEW_API_ADMIN_USERNAME=your_admin
NEW_API_ADMIN_PASSWORD=your_password

# 可选配置（使用默认值即可）
CACHE_REFRESH_INTERVAL=60
STATS_TIME_RANGE=24
SERVER_PORT=8080
GIN_MODE=release
HISTORY_RETENTION=7
TARGET_GROUPS=claude-code-慢速,claude-code-高速
```

### 2. 构建并启动服务

```bash
# 构建 Docker 镜像（首次部署或代码更新后）
docker-compose build

# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f
```

### 3. 访问仪表板

打开浏览器访问：`http://your-server-ip:8080`

### 4. 停止服务

```bash
docker-compose down
```

## 管理命令

### 查看运行状态

```bash
docker-compose ps
```

### 查看实时日志

```bash
docker-compose logs -f dashboard
```

### 重启服务

```bash
docker-compose restart
```

### 更新镜像

```bash
docker-compose pull
docker-compose up -d
```

### 清理数据

```bash
# 清理所有数据（谨慎操作）
rm -rf data/
rm -rf logs/
```

## 故障排查

### 1. 无法连接到 New-API

检查 `.env` 文件中的 `NEW_API_URL` 是否正确，确保可以从 Docker 容器内访问。

```bash
# 测试连接
docker-compose exec dashboard wget -O- ${NEW_API_URL}/api/status
```

### 2. 认证失败

检查管理员用户名和密码是否正确：

```bash
# 查看日志中的错误信息
docker-compose logs dashboard | grep -i "auth\|login\|error"
```

### 3. 前端无法访问

检查防火墙是否开放了 8080 端口：

```bash
# 测试端口
curl http://localhost:8080/api/health
```

### 4. 数据库错误

检查 data 目录权限：

```bash
# 确保有写权限
chmod 755 data/
ls -la data/
```

## 性能优化

### 调整刷新频率

如果 New-API 服务器负载较高，可以增加刷新间隔：

```env
CACHE_REFRESH_INTERVAL=300  # 5 分钟
```

### 调整历史数据保留时间

```env
HISTORY_RETENTION=3  # 只保留 3 天的历史数据
```

## 备份与恢复

### 备份数据库

```bash
cp data/history.db data/history.db.backup
```

### 恢复数据库

```bash
docker-compose down
cp data/history.db.backup data/history.db
docker-compose up -d
```

## 监控指标

### 健康检查

```bash
curl http://localhost:8080/api/health
```

返回示例：
```json
{
  "success": true,
  "data": {
    "status": "ok",
    "last_update": "2025-11-28T10:30:00Z"
  }
}
```

### 查看统计数据

```bash
# 获取分组统计
curl http://localhost:8080/api/stats/group/claude-code-慢速

# 获取所有分组
curl http://localhost:8080/api/stats/groups
```

## 安全建议

1. **使用 HTTPS**：建议通过 Nginx 反向代理并配置 SSL 证书
2. **限制访问**：配置防火墙规则，仅允许特定 IP 访问
3. **定期更新**：及时更新 Docker 镜像和依赖包
4. **备份数据**：定期备份 SQLite 数据库文件

## 高级配置

### 使用 Nginx 反向代理

```nginx
server {
    listen 80;
    server_name dashboard.your-domain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### 监控多个分组

编辑 `.env` 文件：

```env
TARGET_GROUPS=group1,group2,group3,group4
```

## 问题反馈

如遇到问题，请提供以下信息：

1. Docker 版本：`docker --version`
2. 错误日志：`docker-compose logs dashboard`
3. 环境配置：`.env` 文件内容（隐藏敏感信息）
4. 系统信息：`uname -a`
