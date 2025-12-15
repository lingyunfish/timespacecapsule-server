#!/bin/bash

# Protocol Buffers 生成脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}开始生成 Protocol Buffers 文件...${NC}"

# 检查 protoc 是否安装
if ! command -v protoc &> /dev/null; then
    echo -e "${RED}错误: protoc 未安装${NC}"
    echo "请先安装 Protocol Buffers 编译器"
    exit 1
fi

# 检查 Go 插件是否安装
if ! command -v protoc-gen-go &> /dev/null; then
    echo -e "${YELLOW}警告: protoc-gen-go 未安装，正在安装...${NC}"
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
fi

if ! command -v protoc-gen-go-grpc &> /dev/null; then
    echo -e "${YELLOW}警告: protoc-gen-go-grpc 未安装，正在安装...${NC}"
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
fi

# 设置目录
PROTO_DIR="../proto"
GO_OUT_DIR="./gen"

# 检查 proto 目录是否存在
if [ ! -d "$PROTO_DIR" ]; then
    echo -e "${RED}错误: $PROTO_DIR 目录不存在${NC}"
    exit 1
fi

# 生成 Go 代码
echo -e "${GREEN}生成 Go 代码...${NC}"
protoc --go_out=$GO_OUT_DIR --go_opt=paths=source_relative \
       --go-grpc_out=$GO_OUT_DIR --go-grpc_opt=paths=source_relative \
       --proto_path=$PROTO_DIR $PROTO_DIR/*.proto

# 检查生成是否成功
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✅ Protocol Buffers 文件生成成功！${NC}"
    
    # 列出生成的文件
    echo -e "${GREEN}生成的文件:${NC}"
    find $PROTO_DIR -name "*.pb.go" -o -name "*_grpc.pb.go" | while read file; do
        echo -e "  📄 $file"
    done
else
    echo -e "${RED}❌ Protocol Buffers 文件生成失败${NC}"
    exit 1
fi