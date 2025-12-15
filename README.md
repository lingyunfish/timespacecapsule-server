# 时空记忆胶囊 gRPC API

基于 Go 语言和 gRPC 实现的时空记忆胶囊后端 API 服务。

## 功能特性

- 🔐 微信小程序登录认证
- 📍 地理位置服务
- 📸 记忆照片管理
- 💬 评论系统
- 👍 点赞功能
- 📤 文件上传
- 🗺️ 地图服务集成

## 技术栈

- **语言**: Go 1.21+
- **框架**: gRPC
- **数据库**: MySQL 8.0
- **ORM**: GORM
- **认证**: JWT
- **容器化**: Docker & Docker Compose

## 项目结构

```
grpc-api/
├── cmd/                    # 应用入口
│   └── server/
├── internal/               # 内部包
│   ├── config/            # 配置管理
│   ├── handler/           # gRPC 处理器
│   ├── service/           # 业务逻辑
│   └── model/             # 数据模型
├── proto/                 # Protocol Buffers 定义
├── server/                # 服务器实现
├── client/                # 客户端示例
├── docker-compose.yml     # Docker 编排
├── Dockerfile            # Docker 镜像
├── Makefile              # 构建脚本
└── README.md
```

## 快速开始

### 环境要求

- Go 1.21+
- Protocol Buffers 编译器
- MySQL 8.0+
- Docker & Docker Compose (可选)

### 安装依赖

```bash
# 安装 protoc 插件
make install-proto

# 安装 Go 依赖
make deps
```

### 配置环境

```bash
# 复制环境变量文件
cp .env.example .env

# 编辑配置文件
vim .env
```

### 生成 Protocol Buffers

```bash
make proto
```

### 运行服务

#### 方式一：直接运行

```bash
# 开发模式
make dev

# 或者构建后运行
make run
```

#### 方式二：Docker Compose

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f api
```

## API 服务

### 用户服务 (UserService)

- `Login` - 微信登录
- `GetUserInfo` - 获取用户信息
- `UpdateUser` - 更新用户信息
- `GetUserStats` - 获取用户统计

### 地点服务 (LocationService)

- `GetNearbyLocations` - 获取附近记忆点
- `GetLocationDetail` - 获取地点详情
- `SearchLocations` - 搜索地点
- `CreateLocation` - 创建新地点

### 记忆服务 (MemoryService)

- `GetLocationMemories` - 获取地点的记忆列表
- `PublishMemory` - 发布记忆
- `GetMemoryDetail` - 获取记忆详情
- `LikeMemory` - 点赞记忆
- `UnlikeMemory` - 取消点赞
- `GetUserMemories` - 获取用户的记忆列表

### 评论服务 (CommentService)

- `GetComments` - 获取评论列表
- `CreateComment` - 发表评论
- `DeleteComment` - 删除评论

### 上传服务 (UploadService)

- `UploadImage` - 上传图片

### 地理服务 (GeoService)

- `ReverseGeocode` - 逆地理编码
- `VerifyLocation` - 验证用户位置

## 数据库设计

### 主要表结构

- `users` - 用户表
- `user_stats` - 用户统计表
- `locations` - 地点表
- `memories` - 记忆表
- `memory_likes` - 记忆点赞表
- `comments` - 评论表

## 开发指南

### 添加新的服务

1. 在 `proto/` 目录下定义 Protocol Buffers
2. 运行 `make proto` 生成代码
3. 在 `internal/service/` 实现业务逻辑
4. 在 `internal/handler/` 实现 gRPC 处理器
5. 在 `server/server.go` 注册服务

### 代码规范

```bash
# 格式化代码
make fmt

# 代码检查
make lint

# 运行测试
make test
```

## 部署

### Docker 部署

```bash
# 构建镜像
make docker-build

# 运行容器
make docker-run
```

### 生产环境

1. 配置环境变量
2. 设置数据库连接
3. 配置微信小程序参数
4. 设置文件上传路径
5. 配置地图服务 API Key

## 监控和日志

- 使用 gRPC 反射进行调试
- 集成健康检查
- 结构化日志输出

## 安全考虑

- JWT Token 认证
- 输入参数验证
- SQL 注入防护
- 文件上传安全检查
- 位置验证机制

## 性能优化

- 数据库索引优化
- 连接池配置
- 缓存策略
- 分页查询

## 贡献指南

1. Fork 项目
2. 创建特性分支
3. 提交更改
4. 推送到分支
5. 创建 Pull Request

## 许可证

MIT License

## 联系方式

如有问题，请提交 Issue 或联系开发团队。