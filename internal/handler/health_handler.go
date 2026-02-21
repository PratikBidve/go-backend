package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/prateekbidve/go-backend/internal/dto"
	"github.com/prateekbidve/go-backend/pkg/utils"
)

type HealthHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewHealthHandler(db *gorm.DB, redis *redis.Client) *HealthHandler {
	return &HealthHandler{db: db, redis: redis}
}

func (h *HealthHandler) Health(c *gin.Context) {
	resp := dto.HealthResponse{Status: "ok", Database: "ok", Redis: "ok"}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		resp.Status = "degraded"
		resp.Database = "unavailable"
	}

	if err := h.redis.Ping(ctx).Err(); err != nil {
		resp.Status = "degraded"
		resp.Redis = "unavailable"
	}

	if resp.Status == "ok" {
		utils.RespondOK(c, "healthy", resp)
	} else {
		utils.RespondError(c, 503, "service degraded")
	}
}

func (h *HealthHandler) Liveness(c *gin.Context) {
	utils.RespondOK(c, "alive", nil)
}

func (h *HealthHandler) Readiness(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		utils.RespondError(c, 503, "database not ready")
		return
	}

	if err := h.redis.Ping(ctx).Err(); err != nil {
		utils.RespondError(c, 503, "redis not ready")
		return
	}

	utils.RespondOK(c, "ready", nil)
}
