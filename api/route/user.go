package route

import (
	"github.com/chetan03/drivago-user/internal/handler"
	"github.com/gin-gonic/gin"
)

func setupUserRoutes(engine *gin.Engine, userHandler *handler.UserHandler, userAuthMiddleware gin.HandlerFunc) {
	engine.POST("/auth/register/password", userHandler.RegisterWithPassword)
	engine.POST("/auth/register/google", userHandler.RegisterWithGoogle)
	engine.POST("/auth/register/driver/password", userHandler.RegisterDriverWithPassword)
	engine.POST("/auth/register/driver/google", userHandler.RegisterDriverWithGoogle)
	authenticated := engine.Group("", userAuthMiddleware)
	authenticated.PATCH("/users/me/profile", userHandler.CompleteProfile)
	authenticated.PATCH("/users/me/driver-profile", userHandler.CompleteDriverProfile)

	userGroup := engine.Group("api/v1/users")
	{
		userGroup.GET("/:id", userHandler.GetUserByID)
	}
}
