#!/bin/bash

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}================================${NC}"
echo -e "${GREEN}New-API 延迟监控仪表板 - 快速启动${NC}"
echo -e "${GREEN}================================${NC}"
echo ""

# 检查 .env 文件
if [ ! -f .env ]; then
    echo -e "${YELLOW}[1/4] 配置环境变量${NC}"
    echo -e "${RED}错误: .env 文件不存在${NC}"
    echo -e "请复制 .env.example 并填写配置："
    echo -e "  ${GREEN}cp .env.example .env${NC}"
    echo -e "  ${GREEN}nano .env  # 或使用其他编辑器${NC}"
    echo ""
    echo -e "必需配置项："
    echo -e "  - NEW_API_URL          (New-API 服务器地址)"
    echo -e "  - NEW_API_ADMIN_USERNAME  (管理员用户名)"
    echo -e "  - NEW_API_ADMIN_PASSWORD  (管理员密码)"
    exit 1
else
    echo -e "${GREEN}[1/4] 环境变量配置 ✓${NC}"
fi

# 检查 Docker
echo -e "${YELLOW}[2/4] 检查 Docker...${NC}"
if ! command -v docker &> /dev/null; then
    echo -e "${RED}错误: Docker 未安装${NC}"
    echo -e "请先安装 Docker: https://docs.docker.com/get-docker/"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo -e "${RED}错误: Docker Compose 未安装${NC}"
    echo -e "请先安装 Docker Compose: https://docs.docker.com/compose/install/"
    exit 1
fi
echo -e "${GREEN}Docker 环境检查 ✓${NC}"

# 创建必要的目录
echo -e "${YELLOW}[3/4] 创建数据目录...${NC}"
mkdir -p data logs
echo -e "${GREEN}数据目录创建 ✓${NC}"

# 构建并启动
echo -e "${YELLOW}[4/4] 构建并启动服务...${NC}"
echo -e "这可能需要几分钟时间，请耐心等待..."
echo ""

if docker-compose up -d --build; then
    echo ""
    echo -e "${GREEN}================================${NC}"
    echo -e "${GREEN}部署成功！${NC}"
    echo -e "${GREEN}================================${NC}"
    echo ""

    # 获取端口
    PORT=$(grep SERVER_PORT .env | cut -d '=' -f2)
    PORT=${PORT:-8080}

    echo -e "仪表板访问地址："
    echo -e "  ${GREEN}http://localhost:${PORT}${NC}"
    echo -e "  ${GREEN}http://$(hostname -I | awk '{print $1}'):${PORT}${NC}"
    echo ""
    echo -e "查看实时日志："
    echo -e "  ${GREEN}docker-compose logs -f${NC}"
    echo ""
    echo -e "停止服务："
    echo -e "  ${GREEN}docker-compose down${NC}"
    echo ""
    echo -e "重启服务："
    echo -e "  ${GREEN}docker-compose restart${NC}"
    echo ""
else
    echo ""
    echo -e "${RED}================================${NC}"
    echo -e "${RED}部署失败${NC}"
    echo -e "${RED}================================${NC}"
    echo ""
    echo -e "请查看错误日志："
    echo -e "  ${GREEN}docker-compose logs${NC}"
    echo ""
    echo -e "常见问题："
    echo -e "  1. 检查 .env 配置是否正确"
    echo -e "  2. 确保端口未被占用"
    echo -e "  3. 确保 New-API URL 可访问"
    echo ""
    exit 1
fi
