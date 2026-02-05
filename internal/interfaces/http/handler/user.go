// Package handler 定义 HTTP 处理器
// 处理器负责处理 HTTP 请求和响应，作为应用层和外部世界之间的桥梁
//
// 处理器的职责：
// 1. 接收 HTTP 请求
// 2. 参数解析和验证
// 3. 调用应用服务
// 4. 格式化响应
// 5. 错误处理
//
// 处理器不包含业务逻辑，业务逻辑在应用层和领域层
package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"ddd-example/internal/application/dto"
	appservice "ddd-example/internal/application/service"
	domainservice "ddd-example/internal/domain/service"
)

// UserHandler 用户 HTTP 处理器
// 提供用户相关的 HTTP 接口
//
// 为什么需要处理器？
// 1. 解耦 HTTP 层和应用层：处理器负责 HTTP 协议，应用层负责业务逻辑
// 2. 参数处理：解析和验证 HTTP 请求参数
// 3. 响应格式化：将应用层返回的数据转换为 HTTP 响应格式
// 4. 错误处理：将业务错误转换为合适的 HTTP 状态码
type UserHandler struct {
	// userApplicationService 用户应用服务
	// 通过依赖注入获取
	userApplicationService *appservice.UserApplicationService
}

// NewUserHandler 创建用户 HTTP 处理器
//
// 参数：
//   - userApplicationService: 用户应用服务
//
// 返回：
//   - *UserHandler: 用户处理器实例
func NewUserHandler(userApplicationService *appservice.UserApplicationService) *UserHandler {
	return &UserHandler{
		userApplicationService: userApplicationService,
	}
}

// CreateUser 创建用户
// 处理 POST /api/users 请求
//
// 请求体：
//   {
//     "name": "张三",
//     "email": "zhangsan@example.com",
//     "phone": "13800138000"
//   }
//
// 响应：
//   成功：200 OK
//   {
//     "id": "uuid",
//     "name": "张三",
//     "email": "zhangsan@example.com",
//     "phone": "13800138000",
//     "created_at": "2024-01-01T00:00:00Z",
//     "updated_at": "2024-01-01T00:00:00Z"
//   }
//
//   失败：400 Bad Request
//   {
//     "error": "invalid email format"
//   }
//
//   失败：409 Conflict
//   {
//     "error": "email already exists"
//   }
func (h *UserHandler) CreateUser(c *gin.Context) {
	// 解析请求体
	var req dto.CreateUserDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		// 参数验证失败，返回 400
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(
			"invalid request",
			err.Error(),
			"INVALID_REQUEST",
		))
		return
	}

	// 调用应用服务创建用户
	user, err := h.userApplicationService.CreateUser(&req)
	if err != nil {
		// 根据错误类型返回不同的状态码
		if errors.Is(err, domainservice.ErrDuplicateEmail) || errors.Is(err, domainservice.ErrDuplicatePhone) {
			c.JSON(http.StatusConflict, dto.NewErrorResponse(
				"conflict",
				err.Error(),
				"CONFLICT",
			))
			return
		}

		// 其他错误返回 400
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(
			"create user failed",
			err.Error(),
			"CREATE_FAILED",
		))
		return
	}

	// 返回创建成功的用户
	c.JSON(http.StatusOK, user)
}

// GetUser 获取用户
// 处理 GET /api/users/:id 请求
//
// 响应：
//   成功：200 OK
//   {
//     "id": "uuid",
//     "name": "张三",
//     "email": "zhangsan@example.com",
//     "phone": "13800138000",
//     "created_at": "2024-01-01T00:00:00Z",
//     "updated_at": "2024-01-01T00:00:00Z"
//   }
//
//   失败：404 Not Found
//   {
//     "error": "user not found"
//   }
func (h *UserHandler) GetUser(c *gin.Context) {
	// 从路径参数中获取用户 ID
	id := c.Param("id")

	// 调用应用服务获取用户
	user, err := h.userApplicationService.GetUser(id)
	if err != nil {
		if err == appservice.ErrUserNotFound {
			c.JSON(http.StatusNotFound, dto.NewErrorResponse(
				"user not found",
				err.Error(),
				"NOT_FOUND",
			))
			return
		}

		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(
			"get user failed",
			err.Error(),
			"GET_FAILED",
		))
		return
	}

	// 返回用户信息
	c.JSON(http.StatusOK, user)
}

// UpdateUser 更新用户
// 处理 PUT /api/users/:id 请求
//
// 请求体：
//   {
//     "name": "李四",
//     "email": "lisi@example.com",
//     "phone": "13900139000"
//   }
//
// 响应：
//   成功：200 OK
//   {
//     "id": "uuid",
//     "name": "李四",
//     "email": "lisi@example.com",
//     "phone": "13900139000",
//     "created_at": "2024-01-01T00:00:00Z",
//     "updated_at": "2024-01-01T12:00:00Z"
//   }
//
//   失败：404 Not Found
//   {
//     "error": "user not found"
//   }
//
//   失败：409 Conflict
//   {
//     "error": "email already exists"
//   }
func (h *UserHandler) UpdateUser(c *gin.Context) {
	// 从路径参数中获取用户 ID
	id := c.Param("id")

	// 解析请求体
	var req dto.UpdateUserDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		// 参数验证失败，返回 400
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(
			"invalid request",
			err.Error(),
			"INVALID_REQUEST",
		))
		return
	}

	// 调用应用服务更新用户
	user, err := h.userApplicationService.UpdateUser(id, &req)
	if err != nil {
		if err == appservice.ErrUserNotFound {
			c.JSON(http.StatusNotFound, dto.NewErrorResponse(
				"user not found",
				err.Error(),
				"NOT_FOUND",
			))
			return
		}

		if errors.Is(err, domainservice.ErrDuplicateEmail) || errors.Is(err, domainservice.ErrDuplicatePhone) {
			c.JSON(http.StatusConflict, dto.NewErrorResponse(
				"conflict",
				err.Error(),
				"CONFLICT",
			))
			return
		}

		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(
			"update user failed",
			err.Error(),
			"UPDATE_FAILED",
		))
		return
	}

	// 返回更新后的用户
	c.JSON(http.StatusOK, user)
}

// DeleteUser 删除用户
// 处理 DELETE /api/users/:id 请求
//
// 响应：
//   成功：200 OK
//   {
//     "message": "user deleted successfully"
//   }
//
//   失败：404 Not Found
//   {
//     "error": "user not found"
//   }
func (h *UserHandler) DeleteUser(c *gin.Context) {
	// 从路径参数中获取用户 ID
	id := c.Param("id")

	// 调用应用服务删除用户
	err := h.userApplicationService.DeleteUser(id)
	if err != nil {
		if err == appservice.ErrUserNotFound {
			c.JSON(http.StatusNotFound, dto.NewErrorResponse(
				"user not found",
				err.Error(),
				"NOT_FOUND",
			))
			return
		}

		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(
			"delete user failed",
			err.Error(),
			"DELETE_FAILED",
		))
		return
	}

	// 返回成功消息
	c.JSON(http.StatusOK, gin.H{
		"message": "user deleted successfully",
	})
}

// ListUsers 获取用户列表
// 处理 GET /api/users 请求
//
// 响应：
//   成功：200 OK
//   {
//     "users": [...],
//     "total": 10
//   }
func (h *UserHandler) ListUsers(c *gin.Context) {
	// 调用应用服务获取用户列表
	users, err := h.userApplicationService.ListUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(
			"list users failed",
			err.Error(),
			"LIST_FAILED",
		))
		return
	}

	// 返回用户列表
	c.JSON(http.StatusOK, users)
}
