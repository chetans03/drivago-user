package handler

import (
	"strconv"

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

// RegisterWithPassword godoc
// @Summary Register with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterPasswordRequest true "Email and password"
// @Success 201 {object} response.Envelope{data=dto.DrivagoUserResponse}
// @Failure 400 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /auth/register/password [post]
func (uh *UserHandler) RegisterWithPassword(ctx *gin.Context) {
	var req dto.RegisterPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, invalidRequestError(err))
		return
	}

	user, err := uh.us.RegisterWithPassword(ctx, &req)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.Created(ctx, user)
}

// RegisterWithGoogle godoc
// @Summary Register or sign in with Google
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.GoogleAuthRequest true "Google ID token"
// @Success 200 {object} response.Envelope{data=dto.DrivagoUserResponse}
// @Success 201 {object} response.Envelope{data=dto.DrivagoUserResponse}
// @Failure 400 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /auth/register/google [post]
func (uh *UserHandler) RegisterWithGoogle(ctx *gin.Context) {
	var req dto.GoogleAuthRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, invalidRequestError(err))
		return
	}

	result, err := uh.us.RegisterWithGoogleResult(ctx, req.IDToken)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	if result.Created {
		response.Created(ctx, result.User)
		return
	}
	response.OK(ctx, result.User)
}

// RegisterDriverWithPassword godoc
// @Summary Register a driver with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterDriverPasswordRequest true "Email and password"
// @Success 201 {object} response.Envelope{data=dto.DrivagoUserResponse}
// @Failure 400 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /auth/register/driver/password [post]
func (uh *UserHandler) RegisterDriverWithPassword(ctx *gin.Context) {
	var req dto.RegisterDriverPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, invalidRequestError(err))
		return
	}

	user, err := uh.us.RegisterDriverWithPassword(ctx, &req)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.Created(ctx, user)
}

// RegisterDriverWithGoogle godoc
// @Summary Register or sign in as a driver with Google
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.GoogleAuthRequest true "Google ID token"
// @Success 200 {object} response.Envelope{data=dto.DrivagoUserResponse}
// @Success 201 {object} response.Envelope{data=dto.DrivagoUserResponse}
// @Failure 400 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /auth/register/driver/google [post]
func (uh *UserHandler) RegisterDriverWithGoogle(ctx *gin.Context) {
	var req dto.GoogleAuthRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, invalidRequestError(err))
		return
	}

	result, err := uh.us.RegisterDriverWithGoogleResult(ctx, req.IDToken)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	if result.Created {
		response.Created(ctx, result.User)
		return
	}
	response.OK(ctx, result.User)
}

// CompleteProfile godoc
// @Summary Complete the authenticated user's profile
// @Description Requires a valid JWT bearer access token.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CompleteProfileRequest true "Profile details"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /users/me/profile [patch]
func (uh *UserHandler) CompleteProfile(ctx *gin.Context) {
	userID, ok := authenticatedUserID(ctx)
	if !ok {
		response.Fail(ctx, apperror.Unauthorized(apperror.CodeUnauthorized, "Authentication is required"))
		return
	}

	var req dto.CompleteProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, invalidRequestError(err))
		return
	}
	if err := uh.us.CompleteProfile(ctx, userID, &req); err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OK(ctx, nil)
}

// CompleteDriverProfile godoc
// @Summary Complete the authenticated driver's profile
// @Description Requires a valid JWT bearer access token.
// @Tags drivers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CompleteDriverProfileRequest true "Driver profile and license details"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /users/me/driver-profile [patch]
func (uh *UserHandler) CompleteDriverProfile(ctx *gin.Context) {
	userID, ok := authenticatedUserID(ctx)
	if !ok {
		response.Fail(ctx, apperror.Unauthorized(apperror.CodeUnauthorized, "Authentication is required"))
		return
	}

	var req dto.CompleteDriverProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, invalidRequestError(err))
		return
	}
	if err := uh.us.CompleteDriverProfile(ctx, userID, &req); err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OK(ctx, nil)
}

func (uh *UserHandler) GetUserByID(ctx *gin.Context) {
	idstr := ctx.Param("id")

	id, err := strconv.ParseUint(idstr, 10, 64)
	if err != nil {
		response.Fail(ctx, apperror.BadRequest(apperror.CodeValidationFailed, "Invalid user ID").WithErr(err))
		return
	}

	user, err := uh.us.FindUserByIDAndRoleAndDriver(ctx, uint(id))
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OK(ctx, user)
}

func authenticatedUserID(ctx *gin.Context) (uint, bool) {
	// Auth middleware must set this key after validating the caller's credentials.
	value, exists := ctx.Get("user_id")
	if !exists {
		return 0, false
	}
	userID, ok := value.(uint)
	return userID, ok && userID > 0
}

func invalidRequestError(err error) *apperror.AppError {
	return apperror.BadRequest(apperror.CodeValidationFailed, "Invalid request body").
		WithErr(err).WithDetails(map[string]interface{}{"bind_error": err.Error()})
}
