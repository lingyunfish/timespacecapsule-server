#!/bin/bash

# 开发环境启动脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🚀 启动时空记忆胶囊 gRPC 开发服务器${NC}"

# 检查环境变量文件
if [ ! -f ".env" ]; then
    echo -e "${YELLOW}⚠️  .env 文件不存在，从示例文件复制...${NC}"
    cp .env.example .env
    echo -e "${YELLOW}请编辑 .env 文件配置相关参数${NC}"
fi

# 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go 未安装${NC}"
    exit 1
fi

echo -e "${GREEN}📦 安装依赖...${NC}"
go mod tidy
go mod download

echo -e "${GREEN}🔧 生成 Protocol Buffers...${NC}"
make proto

echo -e "${GREEN}🏗️  构建项目...${NC}"
make build

echo -e "${GREEN}🎯 启动服务器...${NC}"
echo -e "${BLUE}服务器将在 http://localhost:8080 启动${NC}"
echo -e "${YELLOW}按 Ctrl+C 停止服务器${NC}"

# 启动服务器
./bin/timespacecapsule-server