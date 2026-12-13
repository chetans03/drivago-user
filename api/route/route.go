package route

import (
	"context"
	"net/http"
	"time"

	_ "github.com/chetan03/drivago-user/docs"
	"github.com/chetan03/drivago-user/internal/config"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type StatusResponse struct {
	Status string `json:"status" example:"ok"`
}

func NewRoute() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	return router
}

func RegisterRoute(route *gin.Engine) {
	route.GET("/healthz", healthCheck)
	route.GET("/readyz", readinessCheck)
	route.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	setupUserRoutes(route)
}

// healthCheck godoc
// @Summary Check service liveness
// @Tags health
// @Produce json
// @Success 200 {object} StatusResponse
// @Router /healthz [get]
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, StatusResponse{Status: "ok"})
}

// readinessCheck godoc
// @Summary Check database readiness
// @Tags health
// @Produce json
// @Success 200 {object} StatusResponse
// @Failure 503 {object} StatusResponse
// @Router /readyz [get]
func readinessCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := config.PingDatabase(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, StatusResponse{Status: "unavailable"})
		return
	}
	c.JSON(http.StatusOK, StatusResponse{Status: "ready"})
}
