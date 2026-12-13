package handler

import (
	"github.com/chetan03/drivago-user/internal/apperror"
	"github.com/chetan03/drivago-user/internal/dto"
	"github.com/chetan03/drivago-user/internal/response"
	"github.com/chetan03/drivago-user/internal/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	us *service.UserService
}

func NewUserHandler(us *service.UserService) *UserHandler {
	return &UserHandler{us: us}
}

// RegisterUser godoc
// @Summary Register a user
// @Description Creates a user account.
// @Tags users
// @Accept json
// @Produce json
// @Param request body dto.DrivagoUserDTO true "User registration details"
// @Success 201 {object} response.Envelope{data=dto.DrivagoUserResponse}
// @Failure 400 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/user/register [post]
func (uh *UserHandler) RegisterUser(ctx *gin.Context) {
	var req dto.DrivagoUserDTO

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, apperror.BadRequest(apperror.CodeValidationFailed, "Invalid request body").
			WithErr(err).WithDetails(map[string]interface{}{"bind_error": err.Error()}))
		return
	}
	resp, err := uh.us.CreateDrivagoUser(ctx, &req)

	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.Created(ctx, resp)
}

// RegisterDriver godoc
// @Summary Register a driver
// @Description Creates a driver account with license details.
// @Tags drivers
// @Accept json
// @Produce json
// @Param request body dto.RegisterDriverRequest true "Driver registration details"
// @Success 201 {object} response.Envelope{data=dto.DriverResponse}
// @Failure 400 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/driver/register [post]
func (uh *UserHandler) RegisterDriver(ctx *gin.Context) {
	var req dto.RegisterDriverRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, apperror.BadRequest(apperror.CodeValidationFailed, "Invalid request body").
			WithErr(err).WithDetails(map[string]interface{}{"bind_error": err.Error()}))
		return
	}

	resp, err := uh.us.CreateDrivagoDriver(ctx, &req)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.Created(ctx, resp)
}

func (uh *UserHandler) GetUserByID(ctx *gin.Context) {}
