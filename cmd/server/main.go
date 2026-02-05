// Package main 是应用程序的入口
// 负责初始化应用程序、配置依赖注入、启动 HTTP 服务器
//
// 主程序的职责：
// 1. 初始化依赖（仓储、服务、处理器）
// 2. 配置 HTTP 路由
// 3. 启动 HTTP 服务器
//
// 主程序应该尽可能简单，大部分逻辑都应该在相应的层中
package main

import (
	"log"

	"github.com/gin-gonic/gin"

	appservice "ddd-example/internal/application/service"
	"ddd-example/internal/domain/service"
	"ddd-example/internal/domain/valueobject"
	"ddd-example/internal/infrastructure/persistence/memory"
	"ddd-example/internal/infrastructure/repository"
	"ddd-example/internal/interfaces/http/handler"
)

// 应用程序的主函数
// 初始化所有依赖并启动 HTTP 服务器
func main() {
	// 步骤 1：初始化基础设施层
	// 创建内存存储（在实际项目中，这里会连接数据库）
	storage := memory.NewMemoryStorage()

	// 步骤 2：创建仓储实现
	// 仓储实现是领域层接口的具体实现
	userRepository := repository.NewUserRepository(storage)

	// 步骤 3：创建领域服务
	// 领域服务需要使用仓储接口
	// 使用匿名函数注入仓储的具体方法
	userDomainService := service.NewUserDomainService(
		// 检查邮箱是否存在的函数
		func(email *valueobject.Email) (bool, error) {
			return userRepository.ExistsByEmail(email)
		},
		// 检查手机号是否存在的函数
		func(phone *valueobject.Phone) (bool, error) {
			return userRepository.ExistsByPhone(phone)
		},
	)

	// 步骤 4：创建应用服务
	// 应用服务需要依赖仓储接口和领域服务
	userApplicationService := appservice.NewUserApplicationService(
		userRepository,
		userDomainService,
	)

	// 步骤 5：创建 HTTP 处理器
	// 处理器需要依赖应用服务
	userHandler := handler.NewUserHandler(userApplicationService)

	// 步骤 6：创建 Gin 路由引擎
	// Gin 是一个高性能的 HTTP Web 框架
	router := gin.Default()

	// 步骤 7：配置路由
	// 定义 API 端点和对应的处理函数
	setupRoutes(router, userHandler)

	// 步骤 8：启动 HTTP 服务器
	// 监听 8080 端口
	log.Println("Server starting on port 8080...")
	log.Fatal(router.Run(":8080"))
}

// setupRoutes 配置 HTTP 路由
//
// 参数：
//   - router: Gin 路由引擎
//   - userHandler: 用户处理器
func setupRoutes(router *gin.Engine, userHandler *handler.UserHandler) {
	// 创建 API 路由组
	// 所有 API 路径都以 /api 开头
	api := router.Group("/api")

	// 用户相关路由
	// GET    /api/users        - 获取用户列表
	// POST   /api/users        - 创建用户
	// GET    /api/users/:id    - 获取用户详情
	// PUT    /api/users/:id    - 更新用户
	// DELETE /api/users/:id    - 删除用户
	users := api.Group("/users")
	{
		users.GET("", userHandler.ListUsers)       // 获取用户列表
		users.POST("", userHandler.CreateUser)      // 创建用户
		users.GET("/:id", userHandler.GetUser)     // 获取用户详情
		users.PUT("/:id", userHandler.UpdateUser)   // 更新用户
		users.DELETE("/:id", userHandler.DeleteUser) // 删除用户
	}

	// 健康检查路由
	// 用于监控和负载均衡器检查服务状态
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
}
