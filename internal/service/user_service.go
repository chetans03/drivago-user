package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/chetan03/drivago-user/internal/apperror"
	"github.com/chetan03/drivago-user/internal/domain"
	"github.com/chetan03/drivago-user/internal/dto"
	"github.com/chetan03/drivago-user/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

const (
	RoleUser   = "user"
	RoleDriver = "driver"
	RoleAdmin  = "admin"
	RoleHelp   = "help"
)

const (
	authProviderLocal  = "local"
	authProviderGoogle = "google"
)

type UserRepository interface {
	CreateMinimalUserWithIdentity(context.Context, *model.DrivagoUser, *model.UserAuthIdentity) error
	FindUserByEmail(context.Context, string) (*model.DrivagoUser, error)
	FindUserByID(context.Context, uint) (*model.DrivagoUser, error)
	FindUserByIDAndRoleAndDriver(context.Context, uint) (*model.DrivagoUser, error)
	FindIdentityByProviderSubject(context.Context, string, string) (*model.UserAuthIdentity, error)
	AddIdentity(context.Context, *model.UserAuthIdentity) error
	UpdateProfile(context.Context, uint, *model.DrivagoUser) error
	UpdateProfileAndCreateDriver(context.Context, uint, *model.DrivagoUser, *model.DrivagoDriver) error
}

type RoleRepository interface {
	FindRoleByName(context.Context, string) (*model.DrivagoRole, error)
}

type GoogleVerifier interface {
	Verify(context.Context, string) (*domain.GoogleIdentity, error)
}

type GoogleAuthResult struct {
	User    *dto.DrivagoUserResponse
	Created bool
}

type UserService struct {
	users          UserRepository
	roles          RoleRepository
	googleVerifier GoogleVerifier
}

func NewUserService(users UserRepository, roles RoleRepository, googleVerifier GoogleVerifier) *UserService {
	return &UserService{users: users, roles: roles, googleVerifier: googleVerifier}
}

func (s *UserService) RegisterWithPassword(ctx context.Context, req *dto.RegisterPasswordRequest) (*dto.DrivagoUserResponse, error) {
	return s.registerPassword(ctx, req, RoleUser)
}

func (s *UserService) RegisterDriverWithPassword(ctx context.Context, req *dto.RegisterDriverPasswordRequest) (*dto.DrivagoUserResponse, error) {
	if req == nil {
		return nil, apperror.BadRequest(apperror.CodeValidationFailed, "Invalid registration request")
	}
	return s.registerPassword(ctx, &dto.RegisterPasswordRequest{
		Email:    req.Email,
		Password: req.Password,
	}, RoleDriver)
}

func (s *UserService) FindUserByIDAndRoleAndDriver(ctx context.Context, userID uint) (*dto.DrivagoUserResponse, error) {
	user, err := s.users.FindUserByIDAndRoleAndDriver(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, apperror.NotFound(apperror.CodeUserNotFound, "User not found")
		}
		return nil, apperror.Internal(err)
	}

	if user.Role.RoleName == RoleDriver && user.Driver != nil {
		return user.ToDriverResponse(user.Role.RoleName, user.Driver), nil
	}

	return user.ToResponse(user.Role.RoleName), nil
}

func (s *UserService) registerPassword(ctx context.Context, req *dto.RegisterPasswordRequest, roleName string) (*dto.DrivagoUserResponse, error) {
	if req == nil || strings.TrimSpace(req.Email) == "" || req.Password == "" {
		return nil, apperror.BadRequest(apperror.CodeValidationFailed, "Email and password are required")
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		return nil, apperror.BadRequest(apperror.CodeValidationFailed, "Password must be between 8 and 72 bytes")
	}

	email := normalizeEmail(req.Email)
	_, err := s.users.FindUserByEmail(ctx, email)
	if err == nil {
		return nil, userExistsError(map[string]interface{}{"email": "already registered"})
	}
	if !errors.Is(err, domain.ErrUserNotFound) {
		return nil, apperror.Internal(err)
	}

	role, err := s.findRole(ctx, roleName)
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	password := string(hash)
	user := &model.DrivagoUser{
		Email:            email,
		Password:         &password,
		RoleID:           role.ID,
		EmailVerified:    false,
		ProfileCompleted: false,
	}
	identity := &model.UserAuthIdentity{
		Provider:        authProviderLocal,
		ProviderSubject: email,
		EmailClaim:      email,
		IsVerified:      false,
	}
	if err := s.users.CreateMinimalUserWithIdentity(ctx, user, identity); err != nil {
		return nil, registrationError(err)
	}
	return user.ToResponse(role.RoleName), nil
}

func (s *UserService) RegisterWithGoogle(ctx context.Context, idToken string) (*dto.DrivagoUserResponse, error) {
	result, err := s.RegisterWithGoogleResult(ctx, idToken)
	if err != nil {
		return nil, err
	}
	return result.User, nil
}

func (s *UserService) RegisterWithGoogleResult(ctx context.Context, idToken string) (*GoogleAuthResult, error) {
	return s.registerGoogle(ctx, idToken, RoleUser)
}

func (s *UserService) RegisterDriverWithGoogle(ctx context.Context, idToken string) (*dto.DrivagoUserResponse, error) {
	result, err := s.RegisterDriverWithGoogleResult(ctx, idToken)
	if err != nil {
		return nil, err
	}
	return result.User, nil
}

func (s *UserService) RegisterDriverWithGoogleResult(ctx context.Context, idToken string) (*GoogleAuthResult, error) {
	return s.registerGoogle(ctx, idToken, RoleDriver)
}

func (s *UserService) registerGoogle(ctx context.Context, idToken, requestedRoleName string) (*GoogleAuthResult, error) {
	if s.googleVerifier == nil {
		return nil, apperror.Internal(domain.ErrGoogleVerifierNotConfigured)
	}
	claims, err := s.googleVerifier.Verify(ctx, idToken)
	if err != nil {
		if errors.Is(err, domain.ErrGoogleVerifierNotConfigured) {
			return nil, apperror.Internal(err)
		}
		return nil, apperror.BadRequest(apperror.CodeOAuthInvalid, "Google ID token is invalid").WithErr(err)
	}
	if claims == nil || strings.TrimSpace(claims.Subject) == "" || strings.TrimSpace(claims.Email) == "" {
		return nil, apperror.BadRequest(apperror.CodeOAuthInvalid, "Google ID token is missing required claims")
	}
	if !claims.EmailVerified {
		return nil, apperror.BadRequest(apperror.CodeOAuthEmailUnverified, "Google account email is not verified")
	}

	email := normalizeEmail(claims.Email)
	identity, err := s.users.FindIdentityByProviderSubject(ctx, authProviderGoogle, claims.Subject)
	if err == nil {
		user, err := s.users.FindUserByID(ctx, identity.UserID)
		if err != nil {
			return nil, userLookupError(err)
		}
		actualRoleName, err := roleNameForUser(user)
		if err != nil {
			return nil, err
		}
		if actualRoleName != requestedRoleName {
			return nil, userExistsError(map[string]interface{}{"role": "account already has a different role"})
		}
		return &GoogleAuthResult{User: user.ToResponse(actualRoleName)}, nil
	}
	if !errors.Is(err, domain.ErrIdentityNotFound) {
		return nil, apperror.Internal(err)
	}

	existing, err := s.users.FindUserByEmail(ctx, email)
	if err == nil {
		existing, err = s.users.FindUserByID(ctx, existing.ID)
		if err != nil {
			return nil, userLookupError(err)
		}
		if err := s.authorizeIdentityLink(ctx, existing, email, requestedRoleName); err != nil {
			return nil, err
		}
		actualRoleName, err := roleNameForUser(existing)
		if err != nil {
			return nil, err
		}
		googleIdentity := &model.UserAuthIdentity{
			UserID:          existing.ID,
			Provider:        authProviderGoogle,
			ProviderSubject: claims.Subject,
			EmailClaim:      claims.Email,
			IsVerified:      true,
		}
		if err := s.users.AddIdentity(ctx, googleIdentity); err != nil {
			return nil, registrationError(err)
		}
		existing.EmailVerified = true
		return &GoogleAuthResult{User: existing.ToResponse(actualRoleName)}, nil
	}
	if !errors.Is(err, domain.ErrUserNotFound) {
		return nil, apperror.Internal(err)
	}

	role, err := s.findRole(ctx, requestedRoleName)
	if err != nil {
		return nil, err
	}
	user := &model.DrivagoUser{
		Email:            email,
		RoleID:           role.ID,
		EmailVerified:    true,
		ProfileCompleted: false,
	}
	googleIdentity := &model.UserAuthIdentity{
		Provider:        authProviderGoogle,
		ProviderSubject: claims.Subject,
		EmailClaim:      claims.Email,
		IsVerified:      true,
	}
	if err := s.users.CreateMinimalUserWithIdentity(ctx, user, googleIdentity); err != nil {
		return nil, registrationError(err)
	}
	return &GoogleAuthResult{User: user.ToResponse(role.RoleName), Created: true}, nil
}

func (s *UserService) authorizeIdentityLink(ctx context.Context, user *model.DrivagoUser, email, requestedRole string) error {
	roleName, err := roleNameForUser(user)
	if err != nil {
		return err
	}
	if roleName != requestedRole {
		return userExistsError(map[string]interface{}{"role": "account already has a different role"})
	}

	localIdentity, err := s.users.FindIdentityByProviderSubject(ctx, authProviderLocal, email)
	if err == nil {
		if !localIdentity.IsVerified {
			return apperror.Conflict(
				apperror.CodeUserExists,
				"An account with this email already exists; sign in with your password to link Google",
			)
		}
		return nil
	}
	if !errors.Is(err, domain.ErrIdentityNotFound) {
		return apperror.Internal(err)
	}
	if user.Password != nil && !user.EmailVerified {
		return apperror.Conflict(
			apperror.CodeUserExists,
			"An account with this email already exists; sign in with your password to link Google",
		)
	}
	return nil
}

func (s *UserService) CompleteProfile(ctx context.Context, userID uint, req *dto.CompleteProfileRequest) error {
	if req == nil {
		return apperror.BadRequest(apperror.CodeValidationFailed, "Invalid profile request")
	}
	if _, err := s.users.FindUserByID(ctx, userID); err != nil {
		return userLookupError(err)
	}
	phone := req.Phone
	patch := &model.DrivagoUser{
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		Phone:            &phone,
		ProfileUrl:       req.ProfileUrl,
		ProfileCompleted: true,
	}
	if err := s.users.UpdateProfile(ctx, userID, patch); err != nil {
		return registrationError(err)
	}
	return nil
}

func (s *UserService) CompleteDriverProfile(ctx context.Context, userID uint, req *dto.CompleteDriverProfileRequest) error {
	if req == nil {
		return apperror.BadRequest(apperror.CodeValidationFailed, "Invalid driver profile request")
	}
	if !req.LicenseExpiry.After(time.Now()) {
		return expiredLicenseError()
	}
	user, err := s.users.FindUserByID(ctx, userID)
	if err != nil {
		return userLookupError(err)
	}
	roleName, err := roleNameForUser(user)
	if err != nil {
		return err
	}
	if roleName != RoleDriver {
		return apperror.Forbidden(apperror.CodeUnauthorized, "A driver account is required")
	}

	phone := req.Phone
	patch := &model.DrivagoUser{
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		Phone:            &phone,
		ProfileUrl:       req.ProfileUrl,
		ProfileCompleted: true,
	}
	driver := &model.DrivagoDriver{
		UserID:             userID,
		LicenseNo:          req.LicenseNo,
		LicenseExpiry:      req.LicenseExpiry,
		IsProfileCompleted: true,
	}
	if err := s.users.UpdateProfileAndCreateDriver(ctx, userID, patch, driver); err != nil {
		return registrationError(err)
	}
	return nil
}

func (s *UserService) findRole(ctx context.Context, name string) (*model.DrivagoRole, error) {
	role, err := s.roles.FindRoleByName(ctx, name)
	if err != nil {
		if errors.Is(err, domain.ErrRoleNotFound) {
			return nil, apperror.Internal(errors.New("required role '" + name + "' is not configured"))
		}
		return nil, apperror.Internal(err)
	}
	if role == nil || role.RoleName != name {
		return nil, apperror.Internal(errors.New("required role '" + name + "' is not configured"))
	}
	return role, nil
}

func roleNameForUser(user *model.DrivagoUser) (string, error) {
	if user.Role == nil || user.Role.RoleName == "" {
		return "", apperror.Internal(errors.New("user role was not loaded"))
	}
	return user.Role.RoleName, nil
}

func userLookupError(err error) error {
	if errors.Is(err, domain.ErrUserNotFound) {
		return apperror.NotFound(apperror.CodeUserNotFound, "User not found")
	}
	return apperror.Internal(err)
}

func registrationError(err error) error {
	if !isUniqueViolation(err) {
		if errors.Is(err, domain.ErrUserNotFound) {
			return apperror.NotFound(apperror.CodeUserNotFound, "User not found")
		}
		return apperror.Internal(err)
	}
	return userExistsError(detailsFromUniqueErr(err))
}

func userExistsError(details map[string]interface{}) *apperror.AppError {
	code := apperror.CodeUserExists
	if details["license_no"] != nil {
		code = apperror.CodeLicenseTaken
	}
	return apperror.Conflict(code, "An account with these details already exists").WithDetails(details)
}

func isUniqueViolation(err error) bool {
	var postgresErr *pgconn.PgError
	return errors.As(err, &postgresErr) && postgresErr.Code == "23505"
}

func detailsFromUniqueErr(err error) map[string]interface{} {
	msg := strings.ToLower(err.Error())
	var postgresErr *pgconn.PgError
	if errors.As(err, &postgresErr) {
		msg += " " + strings.ToLower(postgresErr.ConstraintName) + " " + strings.ToLower(postgresErr.Detail)
	}
	for _, field := range []string{"phone", "email", "license_no"} {
		if strings.Contains(msg, field) {
			return map[string]interface{}{field: "already registered"}
		}
	}
	if strings.Contains(msg, "provider_subject") || strings.Contains(msg, "idx_provider_subject") {
		return map[string]interface{}{"email": "already registered"}
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func expiredLicenseError() *apperror.AppError {
	return apperror.BadRequest(
		apperror.CodeLicenseExpired,
		"License is expired",
	).WithDetails(map[string]interface{}{
		"license_expiry": "must be a future date",
	})
}
