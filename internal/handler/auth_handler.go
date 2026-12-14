package handler

import (
	"github.com/chetan03/drivago-user/internal/dto"
	"github.com/chetan03/drivago-user/internal/response"
	"github.com/chetan03/drivago-user/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// SignInWithPassword godoc
// @Summary Sign in with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.SignInPasswordRequest true "Email and password"
// @Success 200 {object} response.Envelope{data=dto.SignInResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /auth/signin/password [post]
func (h *AuthHandler) SignInWithPassword(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	ctx.Header("Pragma", "no-cache")
	var req dto.SignInPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, invalidRequestError(err))
		return
	}

	result, err := h.auth.SignInWithPassword(ctx, &req)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OK(ctx, result)
}

// SignInWithGoogle godoc
// @Summary Sign in with Google
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.GoogleAuthRequest true "Google ID token"
// @Success 200 {object} response.Envelope{data=dto.SignInResponse}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /auth/signin/google [post]
func (h *AuthHandler) SignInWithGoogle(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	ctx.Header("Pragma", "no-cache")
	var req dto.GoogleAuthRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Fail(ctx, invalidRequestError(err))
		return
	}

	result, err := h.auth.SignInWithGoogle(ctx, req.IDToken)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OK(ctx, result)
}
