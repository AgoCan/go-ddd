# 快速入门指南

## 项目简介

这是一个完整的 Go 语言领域驱动设计（DDD）示例项目，实现了用户管理系统。

## 前置要求

- Go 1.21 或更高版本
- 基本的 Go 语言知识
- 了解 RESTful API

## 安装步骤

### 1. 安装依赖

```bash
go mod download
```

或使用国内镜像：

```bash
GOPROXY=https://goproxy.cn go mod download
```

### 2. 编译项目

```bash
go build -o bin/server cmd/server/main.go
```

### 3. 运行项目

```bash
./bin/server
```

服务启动后，会监听 `http://localhost:8080`

## API 接口说明

### 1. 创建用户

**接口：** `POST /api/users`

**请求体：**
```json
{
  "name": "张三",
  "email": "zhangsan@example.com",
  "phone": "13800138000"
}
```

**响应（200 OK）：**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "张三",
  "email": "zhangsan@example.com",
  "phone": "13800138000",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

**错误响应：**

- 400 Bad Request：参数无效
  ```json
  {
    "error": "invalid email format",
    "message": "...",
    "code": "INVALID_REQUEST"
  }
  ```

- 409 Conflict：邮箱或手机号已存在
  ```json
  {
    "error": "email already exists",
    "message": "...",
    "code": "CONFLICT"
  }
  ```

### 2. 查询用户列表

**接口：** `GET /api/users`

**响应（200 OK）：**
```json
{
  "users": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "张三",
      "email": "zhangsan@example.com",
      "phone": "13800138000",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 1
}
```

### 3. 查询用户详情

**接口：** `GET /api/users/:id`

**响应（200 OK）：**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "张三",
  "email": "zhangsan@example.com",
  "phone": "13800138000",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

**错误响应：**

- 404 Not Found：用户不存在
  ```json
  {
    "error": "user not found",
    "message": "...",
    "code": "NOT_FOUND"
  }
  ```

### 4. 更新用户

**接口：** `PUT /api/users/:id`

**请求体：**
```json
{
  "name": "张三（更新）",
  "email": "zhangsan_updated@example.com",
  "phone": "13800138000"
}
```

**响应（200 OK）：**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "张三（更新）",
  "email": "zhangsan_updated@example.com",
  "phone": "13800138000",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T12:00:00Z"
}
```

**错误响应：**

- 400 Bad Request：参数无效
- 404 Not Found：用户不存在
- 409 Conflict：邮箱或手机号已存在

### 5. 删除用户

**接口：** `DELETE /api/users/:id`

**响应（200 OK）：**
```json
{
  "message": "user deleted successfully"
}
```

**错误响应：**

- 404 Not Found：用户不存在

## 快速测试

### 使用 curl 测试

#### 创建用户
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "email": "zhangsan@example.com",
    "phone": "13800138000"
  }'
```

#### 查询用户列表
```bash
curl http://localhost:8080/api/users
```

#### 查询用户详情
```bash
curl http://localhost:8080/api/users/{用户ID}
```

#### 更新用户
```bash
curl -X PUT http://localhost:8080/api/users/{用户ID} \
  -H "Content-Type: application/json" \
  -d '{
    "name": "李四",
    "email": "lisi@example.com",
    "phone": "13900139000"
  }'
```

#### 删除用户
```bash
curl -X DELETE http://localhost:8080/api/users/{用户ID}
```

### 使用测试脚本

项目提供了完整的测试脚本 `test.sh`，执行以下命令：

```bash
chmod +x test.sh
./test.sh
```

## 数据验证

### 邮箱格式验证

项目使用正则表达式验证邮箱格式：
- 必须包含 `@` 符号
- `@` 前后必须有内容
- 必须符合标准邮箱格式

**有效邮箱：**
- `user@example.com`
- `test.user@domain.org`

**无效邮箱：**
- `invalid-email`
- `user@`
- `@example.com`

### 手机号格式验证

项目使用正则表达式验证手机号格式：
- 必须是 11 位数字
- 必须以 `1` 开头
- 第二位必须是 `3-9` 之间的数字

**有效手机号：**
- `13800138000`
- `13900139000`

**无效手机号：**
- `12345`
- `12345678901`
- `10800138000`

### 唯一性验证

- 邮箱必须唯一
- 手机号必须唯一

如果尝试创建重复的邮箱或手机号，将返回 409 Conflict 错误。

## 架构说明

本项目采用四层 DDD 架构：

1. **领域层（Domain）**
   - 实体（Entity）
   - 值对象（Value Object）
   - 聚合根（Aggregate Root）
   - 领域服务（Domain Service）
   - 仓储接口（Repository Interface）

2. **应用层（Application）**
   - 应用服务（Application Service）
   - DTO（Data Transfer Object）

3. **基础设施层（Infrastructure）**
   - 仓储实现（Repository Implementation）
   - 持久化（Persistence）

4. **接口层（Interfaces）**
   - HTTP 处理器（Handler）
   - 路由配置

详细的架构说明请参考 `ARCHITECTURE.md` 文档。

## 项目结构

```
ddd-example/
├── cmd/
│   └── server/
│       └── main.go          # 应用入口
├── internal/
│   ├── domain/              # 领域层
│   │   ├── entity/          # 实体
│   │   ├── valueobject/     # 值对象
│   │   ├── aggregate/       # 聚合根
│   │   ├── repository/      # 仓储接口
│   │   └── service/         # 领域服务
│   ├── application/         # 应用层
│   │   ├── service/         # 应用服务
│   │   └── dto/             # 数据传输对象
│   ├── infrastructure/      # 基础设施层
│   │   ├── persistence/     # 持久化实现
│   │   └── repository/      # 仓储实现
│   └── interfaces/          # 接口层
│       └── http/            # HTTP 接口
│           └── handler/     # 处理器
├── bin/                     # 编译输出目录
├── go.mod                   # Go 模块文件
├── go.sum                   # 依赖校验和
├── test.sh                  # 测试脚本
├── README.md                # 项目说明
├── ARCHITECTURE.md          # 架构设计文档
└── QUICKSTART.md            # 快速入门指南
```

## 学习路径

1. **从领域层开始**
   - 阅读 `internal/domain/valueobject/` 了解值对象
   - 阅读 `internal/domain/entity/` 了解实体
   - 阅读 `internal/domain/aggregate/` 了解聚合根

2. **理解应用层**
   - 阅读 `internal/application/service/` 了解应用服务
   - 阅读 `internal/application/dto/` 了解数据传输对象

3. **了解基础设施层**
   - 阅读 `internal/infrastructure/persistence/` 了解持久化实现
   - 阅读 `internal/infrastructure/repository/` 了解仓储实现

4. **查看接口层**
   - 阅读 `internal/interfaces/http/handler/` 了解 HTTP 处理器

5. **理解依赖注入**
   - 查看 `cmd/server/main.go` 了解如何组装各个层

## 常见问题

### Q: 为什么使用内存存储？

A: 内存存储用于演示和学习目的，不需要配置数据库。在生产环境中，应该使用 MySQL、PostgreSQL 等数据库。

### Q: 如何扩展此项目？

A: 可以按照以下方式扩展：
- 添加新的领域（订单、商品等）
- 引入真正的数据库
- 添加用户认证和授权
- 实现分页功能
- 添加日志和监控

### Q: 如何运行测试？

A: 目前项目没有包含单元测试，但你可以为每一层编写测试。建议的测试顺序：
1. 值对象测试
2. 实体测试
3. 聚合根测试
4. 应用服务测试
5. 处理器测试

## 相关文档

- [README.md](README.md) - 项目总体说明
- [ARCHITECTURE.md](ARCHITECTURE.md) - 架构设计详细说明

## 联系方式

如有问题或建议，欢迎提出 Issue 或 Pull Request。
