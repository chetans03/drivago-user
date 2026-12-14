package route

import (
	"context"
	"net/http"
	"time"

	_ "github.com/chetan03/drivago-user/docs"
	"github.com/chetan03/drivago-user/internal/config"
	"github.com/chetan03/drivago-user/internal/handler"
	"github.com/chetan03/drivago-user/internal/repo"
	"github.com/chetan03/drivago-user/internal/security"
	"github.com/chetan03/drivago-user/internal/service"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

const (
	jwtIssuer         = "drivago-user"
	accessTokenExpiry = 15 * time.Minute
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

func RegisterRoute(route *gin.Engine) error {
	users := repo.NewUserRepo(config.DB)
	roles := repo.NewRoleRepo(config.DB)
	googleVerifier := security.NewGoogleIDTokenVerifier(config.GetGoogleClientID())
	jwtManager, err := security.NewJWTManager(config.GetJWTSecret(), jwtIssuer, accessTokenExpiry)
	if err != nil {
		return err
	}
	authService, err := service.NewAuthService(users, googleVerifier, jwtManager)
	if err != nil {
		return err
	}
	userService := service.NewUserService(users, roles, googleVerifier)

	route.GET("/healthz", healthCheck)
	route.GET("/readyz", readinessCheck)
	route.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	setupAuthRoutes(route, handler.NewAuthHandler(authService))
	setupUserRoutes(route, handler.NewUserHandler(userService), jwtManager.Middleware())
	return nil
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
