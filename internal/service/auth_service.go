package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chetan03/drivago-user/internal/apperror"
	"github.com/chetan03/drivago-user/internal/domain"
	"github.com/chetan03/drivago-user/internal/dto"
	"github.com/chetan03/drivago-user/internal/model"
	"golang.org/x/crypto/bcrypt"
)

type AuthRepository interface {
	FindUserByEmail(context.Context, string) (*model.DrivagoUser, error)
	FindUserByID(context.Context, uint) (*model.DrivagoUser, error)
	FindIdentityByProviderSubject(context.Context, string, string) (*model.UserAuthIdentity, error)
}

type AccessTokenIssuer interface {
	Issue(uint, string) (string, time.Time, error)
}

type AuthService struct {
	users          AuthRepository
	googleVerifier GoogleVerifier
	tokenIssuer    AccessTokenIssuer
	dummyHash      []byte
}

func NewAuthService(
	users AuthRepository,
	googleVerifier GoogleVerifier,
	tokenIssuer AccessTokenIssuer,
) (*AuthService, error) {
	// Match bcrypt work for unknown accounts to reduce email enumeration by timing.
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("drivago-invalid-password-sentinel"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("prepare password verifier: %w", err)
	}
	return &AuthService{
		users:          users,
		googleVerifier: googleVerifier,
		tokenIssuer:    tokenIssuer,
		dummyHash:      dummyHash,
	}, nil
}

func (s *AuthService) SignInWithPassword(ctx context.Context, req *dto.SignInPasswordRequest) (*dto.SignInResponse, error) {
	if req == nil || strings.TrimSpace(req.Email) == "" || req.Password == "" {
		return nil, apperror.BadRequest(apperror.CodeValidationFailed, "Email and password are required")
	}
	if len(req.Password) > 72 {
		return nil, apperror.BadRequest(apperror.CodeValidationFailed, "Password must not exceed 72 bytes")
	}

	user, err := s.users.FindUserByEmail(ctx, normalizeEmail(req.Email))
	if errors.Is(err, domain.ErrUserNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(req.Password))
		return nil, invalidCredentialsError()
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if user == nil || user.Password == nil {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(req.Password))
		return nil, invalidCredentialsError()
	}
	if bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(req.Password)) != nil {
		return nil, invalidCredentialsError()
	}

	user, err = s.users.FindUserByID(ctx, user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, invalidCredentialsError()
		}
		return nil, apperror.Internal(err)
	}
	return s.createSignInResponse(user)
}

func (s *AuthService) SignInWithGoogle(ctx context.Context, idToken string) (*dto.SignInResponse, error) {
	if strings.TrimSpace(idToken) == "" {
		return nil, apperror.BadRequest(apperror.CodeValidationFailed, "Google ID token is required")
	}
	if s.googleVerifier == nil {
		return nil, apperror.Internal(domain.ErrGoogleVerifierNotConfigured)
	}

	claims, err := s.googleVerifier.Verify(ctx, idToken)
	if errors.Is(err, domain.ErrGoogleVerifierNotConfigured) {
		return nil, apperror.Internal(err)
	}
	if err != nil || claims == nil ||
		strings.TrimSpace(claims.Subject) == "" ||
		strings.TrimSpace(claims.Email) == "" ||
		!claims.EmailVerified {
		return nil, invalidCredentialsError()
	}

	identity, err := s.users.FindIdentityByProviderSubject(ctx, authProviderGoogle, claims.Subject)
	if errors.Is(err, domain.ErrIdentityNotFound) {
		return nil, invalidCredentialsError()
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if identity == nil || !identity.IsVerified {
		return nil, invalidCredentialsError()
	}

	user, err := s.users.FindUserByID(ctx, identity.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, invalidCredentialsError()
		}
		return nil, apperror.Internal(err)
	}
	return s.createSignInResponse(user)
}

func (s *AuthService) createSignInResponse(user *model.DrivagoUser) (*dto.SignInResponse, error) {
	if user == nil {
		return nil, apperror.Internal(errors.New("authenticated user is missing"))
	}
	roleName, err := roleNameForUser(user)
	if err != nil {
		return nil, err
	}
	if s.tokenIssuer == nil {
		return nil, apperror.Internal(errors.New("access token issuer is not configured"))
	}
	accessToken, expiresAt, err := s.tokenIssuer.Issue(user.ID, roleName)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	expiresIn := int64(time.Until(expiresAt).Seconds())
	if expiresIn < 1 {
		return nil, apperror.Internal(errors.New("access token has already expired"))
	}
	return &dto.SignInResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt.UTC().Format(time.RFC3339),
		ExpiresIn:   expiresIn,
		User:        *user.ToResponse(roleName),
	}, nil
}

func invalidCredentialsError() *apperror.AppError {
	return apperror.Unauthorized(
		apperror.CodeInvalidCredentials,
		"Invalid email, password, or Google credentials",
	)
}
