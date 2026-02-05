# Go DDD 领域驱动设计示例项目

这是一个完整的领域驱动设计（Domain-Driven Design, DDD）架构示例，使用 Go 语言实现。

## 项目简介

本项目以"用户管理系统"为例，展示了如何在实际项目中应用 DDD 架构模式。通过详细的代码注释和文档，帮助开发者理解和掌握 DDD 的核心概念和最佳实践。

## DDD 核心概念

### 1. 领域层（Domain Layer）
- **实体（Entity）**：具有唯一标识的对象，状态会发生变化
- **值对象（Value Object）**：不可变的对象，通过属性值标识身份
- **聚合（Aggregate）**：相关实体和值对象的集合，通过聚合根访问
- **领域服务（Domain Service）**：不属于特定实体的业务逻辑
- **仓储接口（Repository Interface）**：定义持久化操作的抽象

### 2. 应用层（Application Layer）
- **应用服务（Application Service）**：协调领域对象完成用例
- **DTO（Data Transfer Object）**：数据传输对象，用于层间数据传递

### 3. 基础设施层（Infrastructure Layer）
- **仓储实现（Repository Implementation）**：实现领域层定义的仓储接口
- **持久化（Persistence）**：具体的数据库操作实现

### 4. 接口层（Interfaces Layer）
- **HTTP 接口**：对外提供的 RESTful API
- **处理器（Handler）**：处理 HTTP 请求和响应

## 项目结构

```
ddd-example/
├── cmd/                    # 应用入口
│   └── server/
│       └── main.go        # 主程序入口
├── internal/
│   ├── domain/            # 领域层
│   │   ├── entity/        # 实体
│   │   │   └── user.go    # 用户实体
│   │   ├── valueobject/   # 值对象
│   │   │   └── email.go   # 邮箱值对象
│   │   │   └── phone.go   # 手机号值对象
│   │   ├── aggregate/     # 聚合根
│   │   │   └── user.go    # 用户聚合根
│   │   ├── repository/    # 仓储接口
│   │   │   └── user.go    # 用户仓储接口
│   │   └── service/       # 领域服务
│   │       └── user.go    # 用户领域服务
│   ├── application/       # 应用层
│   │   ├── service/       # 应用服务
│   │   │   └── user.go    # 用户应用服务
│   │   └── dto/           # 数据传输对象
│   │       └── user.go    # 用户 DTO
│   ├── infrastructure/    # 基础设施层
│   │   ├── persistence/   # 持久化实现
│   │   │   └── memory/    # 内存存储
│   │   │       └── user.go # 用户持久化实现
│   │   └── repository/    # 仓储实现
│   │       └── user.go    # 用户仓储实现
│   └── interfaces/        # 接口层
│       └── http/          # HTTP 接口
│           └── handler/   # 处理器
│               └── user.go # 用户 HTTP 处理器
├── go.mod                 # Go 模块依赖
├── go.sum                 # 依赖校验和
├── README.md              # 项目说明文档
└── ARCHITECTURE.md        # 架构设计文档
```

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 运行项目

```bash
go run cmd/server/main.go
```

### 3. 测试 API

项目启动后，可以使用以下 API：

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

#### 查询用户
```bash
curl http://localhost:8080/api/users/{id}
```

#### 更新用户
```bash
curl -X PUT http://localhost:8080/api/users/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "name": "李四",
    "email": "lisi@example.com",
    "phone": "13900139000"
  }'
```

#### 删除用户
```bash
curl -X DELETE http://localhost:8080/api/users/{id}
```

## 核心功能说明

### 用户领域模型

用户领域包含以下核心概念：

1. **用户实体**：表示系统中的用户，具有唯一标识和可变状态
2. **邮箱值对象**：封装邮箱的验证逻辑，确保邮箱格式正确
3. **手机号值对象**：封装手机号的验证逻辑，确保手机号格式正确
4. **用户聚合根**：管理用户及其相关对象的边界
5. **用户仓储**：提供用户的持久化操作接口

### 分层职责

| 层级 | 职责 | 特点 |
|------|------|------|
| 领域层 | 封装核心业务逻辑 | 不依赖任何外部框架，纯业务逻辑 |
| 应用层 | 编排业务用例 | 协调领域对象完成业务流程 |
| 基础设施层 | 提供技术支持 | 实现仓储接口、数据库操作等 |
| 接口层 | 对外提供服务 | 处理 HTTP 请求，调用应用层 |

## DDD 设计原则

1. **依赖倒置原则**：高层模块不依赖低层模块，都依赖抽象
2. **单一职责原则**：每个类和模块都有明确的单一职责
3. **开闭原则**：对扩展开放，对修改关闭
4. **接口隔离原则**：客户端不应依赖它不需要的接口

## 学习建议

1. **从领域层开始**：先理解实体、值对象、聚合等核心概念
2. **关注分层边界**：理解各层的职责和依赖关系
3. **实践驱动**：通过修改代码来加深理解
4. **阅读注释**：每个文件都有详细的中文注释

## 常见问题

### Q: 为什么使用值对象？
A: 值对象可以封装验证逻辑，避免重复代码，提高代码的可维护性和安全性。

### Q: 聚合根的作用是什么？
A: 聚合根是聚合的唯一入口点，用于维护聚合内部的一致性边界。

### Q: 为什么仓储接口定义在领域层？
A: 遵循依赖倒置原则，领域层不应依赖基础设施层，而是定义抽象接口。

## 扩展建议

1. **添加新功能**：按照现有结构添加订单、商品等新领域
2. **引入持久化**：使用 MySQL、PostgreSQL 等数据库
3. **添加测试**：编写单元测试和集成测试
4. **集成框架**：引入 gRPC、消息队列等中间件

## 许可证

MIT License
