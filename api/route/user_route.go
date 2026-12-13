package route

import (
	"github.com/chetan03/drivago-user/internal/config"
	"github.com/chetan03/drivago-user/internal/handler"
	"github.com/chetan03/drivago-user/internal/repo"
	"github.com/chetan03/drivago-user/internal/service"
	"github.com/gin-gonic/gin"
)

func setupUserRoutes(engine *gin.Engine) {
	userService := service.NewUserService(repo.NewUserRepo(config.DB), repo.NewRoleRepo(config.DB))
	userHandler := handler.NewUserHandler(userService)

	engine.POST("/api/v1/user/register", userHandler.RegisterUser)
	engine.POST("/api/v1/driver/register", userHandler.RegisterDriver)

	userGroup := engine.Group("api/v1/users")
	{
		userGroup.GET("/:id", userHandler.GetUserByID)
	}
}
