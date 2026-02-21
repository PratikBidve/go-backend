package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/prateekbidve/go-backend/internal/config"
	"github.com/prateekbidve/go-backend/internal/middleware"
	"github.com/prateekbidve/go-backend/internal/models"
	"github.com/prateekbidve/go-backend/internal/repository"
	"github.com/prateekbidve/go-backend/internal/service"
)

func SetupRouter(cfg *config.Config, db *gorm.DB, redisClient *redis.Client, logger *zap.Logger) *gin.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	r.Use(middleware.Recovery(logger))
	r.Use(middleware.RequestLogger(logger))
	r.Use(middleware.SecureHeaders())
	r.Use(middleware.CORSMiddleware(cfg.CORS.AllowedOrigins))
	r.Use(middleware.RateLimiter(redisClient, cfg.RateLimit.Requests, cfg.RateLimit.Duration()))

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, redisClient, cfg.JWT, logger)
	authHandler := NewAuthHandler(authSvc, logger)
	healthHandler := NewHealthHandler(db, redisClient)

	r.GET("/health", healthHandler.Health)
	r.GET("/livez", healthHandler.Liveness)
	r.GET("/readyz", healthHandler.Readiness)

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/logout", authHandler.Logout)
		}

		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT.AccessSecret))
		{
			protected.GET("/auth/me", authHandler.Me)

			admin := protected.Group("/admin")
			admin.Use(middleware.RequireRole(models.RoleAdmin))
			{
				admin.GET("/users", func(c *gin.Context) {
					c.JSON(200, gin.H{"message": "admin users endpoint"})
				})
			}
		}
	}

	return r
}
