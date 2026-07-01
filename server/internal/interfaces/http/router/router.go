package router

import (
	"github.com/gin-gonic/gin"
	"github.com/securelink/server/internal/application/auth"
	"github.com/securelink/server/internal/application/audit"
	"github.com/securelink/server/internal/application/file"
	"github.com/securelink/server/internal/application/friendship"
	"github.com/securelink/server/internal/application/group"
	"github.com/securelink/server/internal/application/message"
	ws "github.com/securelink/server/internal/application/websocket"
	"github.com/securelink/server/internal/application/user"
	"github.com/securelink/server/internal/config"
	"github.com/securelink/server/internal/interfaces/http/handler"
	"github.com/securelink/server/internal/interfaces/http/middleware"
)

// Setup 配置路由
func Setup(
	cfg *config.Config,
	authService *auth.Service,
	userService *user.Service,
	friendshipService *friendship.Service,
	groupService *group.Service,
	msgService *message.Service,
	fileService *file.Service,
	auditService *audit.Service,
	wsHub *ws.Hub,
) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// 全局中间件
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(
		cfg.CORS.AllowedOrigins,
		cfg.CORS.AllowedMethods,
		cfg.CORS.AllowedHeaders,
		cfg.CORS.AllowCredentials,
		cfg.CORS.MaxAge,
	))

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "securelink"})
	})

	// API v1
	v1 := r.Group("/api/v1")

	// 认证路由（无需认证）
	authHandler := handler.NewAuthHandler(authService)
	authGroup := v1.Group("/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.RefreshToken)
	}

	// WebSocket 路由
	v1.GET("/ws", func(c *gin.Context) {
		wsHub.HandleWebSocket(c.Writer, c.Request)
	})

	// 需要认证的路由
	authenticated := v1.Group("")
	authenticated.Use(middleware.JWTAuth(authService))
	{
		// 登出
		authenticated.POST("/auth/logout", authHandler.Logout)

		// 用户相关
		userHandler := handler.NewUserHandler(userService, friendshipService)
		authenticated.GET("/user/profile", userHandler.GetProfile)
		authenticated.GET("/user/search", userHandler.SearchUsers)
		authenticated.GET("/user/:id", userHandler.GetUser)
		authenticated.GET("/user/devices", userHandler.GetDevices)
		authenticated.DELETE("/user/devices/:id", userHandler.RevokeDevice)
		authenticated.PUT("/user/keys", userHandler.UpdateKeys)

		// 好友相关
		authenticated.GET("/friends", userHandler.GetFriends)
		authenticated.GET("/friends/pending", userHandler.GetPendingRequests)
		authenticated.POST("/friends/request", userHandler.SendFriendRequest)
		authenticated.POST("/friends/accept", userHandler.AcceptFriendRequest)
		authenticated.POST("/friends/reject", userHandler.RejectFriendRequest)
		authenticated.DELETE("/friends/:id", userHandler.RemoveFriend)

		// 聊天相关
		chatHandler := handler.NewChatHandler(msgService, groupService, fileService)
		// 群组
		authenticated.POST("/groups", chatHandler.CreateGroup)
		authenticated.GET("/groups", chatHandler.GetUserGroups)
		authenticated.GET("/groups/:id/members", chatHandler.GetGroupMembers)
		authenticated.POST("/groups/:id/members", chatHandler.AddGroupMember)
		authenticated.DELETE("/groups/:id/members/:uid", chatHandler.RemoveGroupMember)

		// 离线消息
		authenticated.GET("/messages/offline", chatHandler.GetOfflineMessages)
		authenticated.POST("/messages/delivered", chatHandler.MarkMessagesDelivered)

		// 文件
		authenticated.POST("/files/upload/init", chatHandler.InitFileUpload)
		authenticated.POST("/files/upload/:id/chunk/:chunk", chatHandler.UploadFileChunk)
		authenticated.POST("/files/upload/:id/complete", chatHandler.CompleteUpload)
		authenticated.GET("/files/:id", chatHandler.GetFileInfo)
		authenticated.GET("/files/:id/chunk/:chunk", chatHandler.DownloadFileChunk)
		authenticated.GET("/files", chatHandler.GetUserFiles)

		// 审计（管理员）
		auditHandler := handler.NewAuditHandler(auditService)
		authenticated.GET("/audit/logs", auditHandler.GetAuditLogs)
		authenticated.GET("/audit/security-events", auditHandler.GetSecurityEvents)

		// 管理员路由
		admin := authenticated.Group("/admin")
		admin.Use(middleware.RequireAdmin())
		{
			admin.GET("/audit/logs", auditHandler.GetAuditLogs)
			admin.GET("/audit/security-events", auditHandler.GetSecurityEvents)
		}
	}

	return r
}
