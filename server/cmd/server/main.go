package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/securelink/server/internal/application/auth"
	"github.com/securelink/server/internal/application/audit"
	"github.com/securelink/server/internal/application/file"
	"github.com/securelink/server/internal/application/friendship"
	"github.com/securelink/server/internal/application/group"
	"github.com/securelink/server/internal/application/message"
	ws "github.com/securelink/server/internal/application/websocket"
	"github.com/securelink/server/internal/application/user"
	"github.com/securelink/server/internal/config"
	"github.com/securelink/server/internal/infrastructure/database"
	"github.com/securelink/server/internal/infrastructure/hash"
	"github.com/securelink/server/internal/infrastructure/jwt"
	"github.com/securelink/server/internal/infrastructure/minio"
	"github.com/securelink/server/internal/infrastructure/redis"
	"github.com/securelink/server/internal/interfaces/http/router"
	"github.com/securelink/server/internal/pkg"
)

// @title SecureLink API
// @version 1.0
// @description 基于零信任架构的端到端加密即时通讯平台API
// @host localhost:8443
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// 加载配置
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 初始化日志
	if err := pkg.InitLogger(&cfg.Log); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer pkg.Logger.Sync()

	pkg.Logger.Info("starting SecureLink server...")

	// 连接数据库
	db, err := database.NewPostgres(&cfg.Database)
	if err != nil {
		pkg.Logger.Fatal("failed to connect to database", pkg.ErrField(err))
	}
	defer db.Close()

	// 运行迁移
	if err := database.RunMigrations(db); err != nil {
		pkg.Logger.Fatal("failed to run migrations", pkg.ErrField(err))
	}
	pkg.Logger.Info("database migrations completed")

	// 连接Redis
	redisClient, err := redis.NewRedis(&cfg.Redis)
	if err != nil {
		pkg.Logger.Fatal("failed to connect to redis", pkg.ErrField(err))
	}
	defer redisClient.Close()

	// 连接MinIO
	minioClient, err := minio.NewMinIO(&cfg.MinIO)
	if err != nil {
		pkg.Logger.Warn("failed to connect to minio (file features disabled)", pkg.ErrField(err))
	}

	// 初始化JWT管理器
	jwtMgr, err := jwt.NewManager(&cfg.JWT)
	if err != nil {
		pkg.Logger.Fatal("failed to init jwt manager", pkg.ErrField(err))
	}

	// 初始化哈希器
	hasher := hash.NewHasher(&cfg.Crypto)

	// 初始化各服务
	msgService := message.NewService(db)
	userService := user.NewService(db)
	friendshipService := friendship.NewService(db)
	groupService := group.NewService(db)
	auditService := audit.NewService(db)

	var fileService *file.Service
	if minioClient != nil {
		fileService = file.NewService(db, minioClient)
	}

	authService := auth.NewService(db, redisClient, jwtMgr, hasher, cfg)

	// 初始化WebSocket Hub
	wsHub := ws.NewHub(jwtMgr, redisClient, msgService)
	go wsHub.Run()

	// 配置路由
	r := router.Setup(cfg, authService, userService, friendshipService, groupService, msgService, fileService, auditService, wsHub)

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// 优雅关闭
	go func() {
		pkg.Logger.Info("server listening", pkg.StrField("addr", srv.Addr))

		if err := srv.ListenAndServeTLS("ssl/server.crt", "ssl/server.key"); err != nil && err != http.ErrServerClosed {
			pkg.Logger.Fatal("server failed", pkg.ErrField(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	pkg.Logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		pkg.Logger.Fatal("server forced to shutdown", pkg.ErrField(err))
	}

	pkg.Logger.Info("server exited")
}


