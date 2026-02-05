# DDD 架构设计文档

## 架构概览

本项目采用严格的四层架构设计，遵循领域驱动设计（DDD）的最佳实践。

## 分层架构

```
┌─────────────────────────────────────────────────────────┐
│                    接口层 (Interfaces)                    │
│  - HTTP 处理器                                           │
│  - 路由配置                                              │
│  - 请求/响应转换                                         │
└──────────────────────┬──────────────────────────────────┘
                       │ 调用
                       ↓
┌─────────────────────────────────────────────────────────┐
│                   应用层 (Application)                    │
│  - 应用服务 (协调业务流程)                               │
│  - DTO (数据传输对象)                                    │
│  - 用例编排                                              │
└──────────────────────┬──────────────────────────────────┘
                       │ 依赖
                       ↓
┌─────────────────────────────────────────────────────────┐
│                    领域层 (Domain)                       │
│  - 实体 (Entity)                                        │
│  - 值对象 (Value Object)                                │
│  - 聚合根 (Aggregate Root)                              │
│  - 领域服务 (Domain Service)                            │
│  - 仓储接口 (Repository Interface)                       │
└──────────────────────┬──────────────────────────────────┘
                       │ 定义抽象
                       ↑
┌─────────────────────────────────────────────────────────┐
│                基础设施层 (Infrastructure)                │
│  - 仓储实现 (Repository Implementation)                 │
│  - 持久化 (Persistence)                                  │
│  - 外部服务集成                                          │
└─────────────────────────────────────────────────────────┘
```

## 各层详细说明

### 1. 领域层 (Domain Layer)

**定位**：最核心的业务逻辑层，不依赖任何外部框架。

**组件**：
- **实体（Entity）**：具有唯一标识的对象，生命周期中状态会变化
  - 特点：有 ID，可变状态，有生命周期
  - 示例：User（用户）

- **值对象（Value Object）**：不可变的对象，通过属性值标识身份
  - 特点：无 ID，不可变，无生命周期
  - 示例：Email（邮箱）、Phone（手机号）

- **聚合根（Aggregate Root）**：相关实体和值对象的集合入口
  - 特点：维护内部一致性边界，外部只能通过聚合根访问
  - 示例：UserAggregate（用户聚合）

- **领域服务（Domain Service）**：不属于特定实体的业务逻辑
  - 特点：无状态，操作多个领域对象或跨聚合操作
  - 示例：UserDomainService（用户领域服务）

- **仓储接口（Repository Interface）**：定义持久化操作的抽象
  - 特点：只定义接口，不涉及具体实现
  - 示例：UserRepository（用户仓储接口）

### 2. 应用层 (Application Layer)

**定位**：用例编排层，协调领域对象完成业务流程。

**组件**：
- **应用服务（Application Service）**：实现具体用例
  - 特点：协调领域对象、事务控制、异常处理
  - 示例：UserApplicationService（用户应用服务）

- **DTO（Data Transfer Object）**：数据传输对象
  - 特点：用于层间数据传递，不包含业务逻辑
  - 示例：CreateUserDTO、UpdateUserDTO、UserDTO

### 3. 基础设施层 (Infrastructure Layer)

**定位**：技术支撑层，实现领域层定义的抽象。

**组件**：
- **仓储实现（Repository Implementation）**：实现领域层定义的仓储接口
  - 特点：具体的数据持久化实现
  - 示例：UserRepositoryImpl（用户仓储实现）

- **持久化（Persistence）**：数据存储机制
  - 特点：内存存储、数据库存储等
  - 示例：MemoryStorage（内存存储）

### 4. 接口层 (Interfaces Layer)

**定位**：对外接口层，处理外部请求。

**组件**：
- **HTTP 处理器（Handler）**：处理 HTTP 请求和响应
  - 特点：路由绑定、参数解析、响应格式化
  - 示例：UserHandler（用户处理器）

## 依赖关系

```
Interfaces → Application → Domain ← Infrastructure
```

**关键点**：
- 所有层都依赖领域层（包括基础设施层）
- 接口层依赖应用层
- 应用层依赖领域层
- 基础设施层依赖领域层的抽象接口

## 领域模型设计

### 用户聚合

```
UserAggregate (聚合根)
├── User (实体)
│   ├── ID: UUID
│   ├── Name: string
│   ├── Email: Email (值对象)
│   ├── Phone: Phone (值对象)
│   ├── CreatedAt: time.Time
│   └── UpdatedAt: time.Time
├── Email (值对象)
│   └── Value: string (带验证逻辑)
└── Phone (值对象)
    └── Value: string (带验证逻辑)
```

### 不变性约束

1. 用户邮箱必须唯一
2. 用户手机号必须唯一
3. 邮箱格式必须正确
4. 手机号格式必须正确
5. 用户名不能为空

## 业务流程示例

### 创建用户流程

```
1. HTTP 请求 → UserHandler.CreateUser()
   ↓
2. 转换 DTO → UserApplicationService.CreateUser()
   ↓
3. 创建值对象 → NewEmail(), NewPhone()
   ↓
4. 创建实体 → NewUser()
   ↓
5. 创建聚合 → NewUserAggregate()
   ↓
6. 领域验证 → UserDomainService.ValidateUser()
   ↓
7. 持久化 → UserRepository.Save()
   ↓
8. 返回结果 ← HTTP 响应
```

## 数据流向

```
外部请求
    ↓
[接口层] JSON 解析 → DTO
    ↓
[应用层] DTO → 领域对象 → 业务逻辑
    ↓
[领域层] 实体、值对象操作 → 业务规则验证
    ↓
[基础设施层] 领域对象 → 数据存储
    ↓
[领域层] 返回领域对象
    ↓
[应用层] 领域对象 → DTO
    ↓
[接口层] DTO → JSON 响应
    ↓
外部响应
```

## 设计原则

### 1. 依赖倒置原则（DIP）
- 高层模块（应用层）不依赖低层模块（基础设施层）
- 都依赖抽象（领域层的接口）

### 2. 单一职责原则（SRP）
- 每个类只有一个改变的 reason
- 实体只负责业务逻辑，不负责持久化

### 3. 开闭原则（OCP）
- 对扩展开放：可以添加新的值对象、新的领域服务
- 对修改封闭：核心业务逻辑稳定

### 4. 接口隔离原则（ISP）
- 客户端不应依赖它不需要的接口
- 仓储接口只定义必要的方法

### 5. 里氏替换原则（LSP）
- 任何子类都应该能替换父类而不影响程序正确性
- 仓储实现可以随时替换

## 命名规范

| 类型 | 命名格式 | 示例 |
|------|---------|------|
| 实体 | 名词 | User, Order |
| 值对象 | 名词 | Email, Phone |
| 聚合根 | 名词 + Aggregate | UserAggregate |
| 领域服务 | 名词 + DomainService | UserDomainService |
| 应用服务 | 名词 + ApplicationService | UserApplicationService |
| 仓储接口 | 名词 + Repository | UserRepository |
| 仓储实现 | 名词 + RepositoryImpl | UserRepositoryImpl |
| DTO | 动作 + 名词 + DTO | CreateUserDTO |
| Handler | 名词 + Handler | UserHandler |

## 错误处理策略

### 1. 领域错误
- 定义在领域层
- 使用自定义错误类型
- 示例：`ErrInvalidEmail`, `ErrDuplicateUser`

### 2. 应用错误
- 定义在应用层
- 封装领域错误
- 提供更友好的错误信息

### 3. 接口错误
- 在接口层转换错误
- 返回适当的 HTTP 状态码
- 示例：400 Bad Request, 404 Not Found

## 扩展方向

### 1. 添加新聚合
- 订单（Order）、商品（Product）等
- 遵循相同的分层结构

### 2. 引入事件驱动
- 领域事件（Domain Event）
- 事件总线（Event Bus）
- 最终一致性

### 3. 添加查询模型
- CQRS 模式
- 读写分离
- 查询服务

### 4. 集成外部服务
- 消息队列
- 缓存服务
- 文件存储

### 5. 添加测试
- 单元测试
- 集成测试
- 领域测试

## 总结

本架构设计的核心思想：
1. **以领域为中心**：业务逻辑集中在领域层
2. **分层清晰**：每层职责明确，边界清晰
3. **依赖倒置**：所有层都依赖领域层的抽象
4. **易于测试**：核心业务逻辑不依赖外部框架
5. **可扩展性**：遵循开闭原则，易于扩展新功能
