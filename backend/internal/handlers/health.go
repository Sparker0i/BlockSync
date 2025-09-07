package handlers

import (
	"net/http"
	"time"

	"twitter-sync/internal/database"
	"twitter-sync/internal/workers"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type HealthHandler struct {
	db     *database.Database
	redis  *redis.Client
	worker *workers.Worker
}

func NewHealthHandler(db *database.Database, redis *redis.Client, worker *workers.Worker) *HealthHandler {
	return &HealthHandler{
		db:     db,
		redis:  redis,
		worker: worker,
	}
}

// Health returns the health status of the application
func (h *HealthHandler) Health(c *gin.Context) {
	status := gin.H{
		"status":    "ok",
		"timestamp": time.Now().UTC(),
		"version":   "1.0.0",
		"services":  gin.H{},
	}

	// Check database connection
	sqlDB, err := h.db.DB.DB()
	if err != nil {
		status["status"] = "error"
		status["services"].(gin.H)["database"] = "error"
	} else {
		if err := sqlDB.Ping(); err != nil {
			status["status"] = "degraded"
			status["services"].(gin.H)["database"] = "error"
		} else {
			status["services"].(gin.H)["database"] = "ok"
		}
	}

	// Check Redis connection
	if err := h.redis.Ping(c.Request.Context()).Err(); err != nil {
		if status["status"] == "ok" {
			status["status"] = "degraded"
		}
		status["services"].(gin.H)["redis"] = "error"
	} else {
		status["services"].(gin.H)["redis"] = "ok"
	}

	// Check queue length
	if queueLength, err := h.worker.GetQueueLength(); err != nil {
		status["services"].(gin.H)["queue"] = "error"
	} else {
		status["services"].(gin.H)["queue"] = gin.H{
			"status": "ok",
			"length": queueLength,
		}
	}

	httpStatus := http.StatusOK
	if status["status"] == "error" {
		httpStatus = http.StatusServiceUnavailable
	} else if status["status"] == "degraded" {
		httpStatus = http.StatusPartialContent
	}

	c.JSON(httpStatus, status)
}

// Ready returns readiness status
func (h *HealthHandler) Ready(c *gin.Context) {
	// Check if all critical services are ready
	ready := true
	services := gin.H{}

	// Database readiness
	sqlDB, err := h.db.DB.DB()
	if err != nil || sqlDB.Ping() != nil {
		ready = false
		services["database"] = false
	} else {
		services["database"] = true
	}

	// Redis readiness
	if h.redis.Ping(c.Request.Context()).Err() != nil {
		ready = false
		services["redis"] = false
	} else {
		services["redis"] = true
	}

	status := gin.H{
		"ready":     ready,
		"timestamp": time.Now().UTC(),
		"services":  services,
	}

	httpStatus := http.StatusOK
	if !ready {
		httpStatus = http.StatusServiceUnavailable
	}

	c.JSON(httpStatus, status)
}

// Live returns liveness status
func (h *HealthHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"alive":     true,
		"timestamp": time.Now().UTC(),
	})
}