package route

import (
	"github.com/chetan03/drivago-user/internal/handler"
	"github.com/gin-gonic/gin"
)

func setupAuthRoutes(engine *gin.Engine, authHandler *handler.AuthHandler) {
	engine.POST("/auth/signin/password", authHandler.SignInWithPassword)
	engine.POST("/auth/signin/google", authHandler.SignInWithGoogle)
}
