package service

import (
	"context"
	"errors"
	"time"

	"github.com/chetan03/drivago-user/internal/apperror"
	"github.com/chetan03/drivago-user/internal/domain"
	"github.com/chetan03/drivago-user/internal/dto"
	"github.com/chetan03/drivago-user/internal/model"
	"golang.org/x/crypto/bcrypt"
)

const (
	RoleUser   = "user"
	RoleDriver = "driver"
	RoleAdmin  = "admin"
	RoleHelp   = "help"
)

type UserRepository interface {
	CreateRegistration(context.Context, *model.DrivagoUser, *model.DrivagoDriver) error
}

type RoleRepository interface {
	FindRoleByName(context.Context, string) (*model.DrivagoRole, error)
}

type UserService struct {
	users UserRepository
	roles RoleRepository
}

func NewUserService(users UserRepository, roles RoleRepository) *UserService {
	return &UserService{users: users, roles: roles}
}

func (s *UserService) CreateDrivagoUser(ctx context.Context, req *dto.DrivagoUserDTO) (*dto.DrivagoUserResponse, error) {
	if req == nil {
		return nil, apperror.BadRequest(apperror.CodeValidationFailed, "Invalid registration request")
	}

	user, roleName, err := s.createRegistration(ctx, &req.BaseRegistration, RoleUser, nil)
	if err != nil {
		return nil, err
	}
	return user.ToResponse(roleName), nil
}

func (s *UserService) CreateDrivagoDriver(ctx context.Context, req *dto.RegisterDriverRequest) (*dto.DriverResponse, error) {
	if req == nil {
		return nil, apperror.BadRequest(apperror.CodeValidationFailed, "Invalid registration request")
	}
	if !req.LicenseExpiry.After(time.Now()) {
		return nil, apperror.BadRequest(
			apperror.CodeValidationFailed,
			"License is expired",
		).WithDetails(map[string]interface{}{
			"license_expiry": "must be a future date",
		})
	}

	driver := &model.DrivagoDriver{
		LicenseNo:     req.LicenseNo,
		LicenseExpiry: req.LicenseExpiry,
	}
	user, roleName, err := s.createRegistration(ctx, &req.BaseRegistration, RoleDriver, driver)
	if err != nil {
		return nil, err
	}

	return &dto.DriverResponse{
		ID:            driver.ID,
		UserID:        user.ID,
		User:          *user.ToResponse(roleName),
		LicenseNo:     driver.LicenseNo,
		LicenseExpiry: driver.LicenseExpiry,
		IsAvailable:   driver.IsAvailable,
		IsVerified:    driver.IsVerified,
		CreatedAt:     driver.CreatedAt,
		UpdatedAt:     driver.UpdatedAt,
	}, nil
}

func (s *UserService) createRegistration(
	ctx context.Context,
	base *dto.BaseRegistration,
	roleName string,
	driver *model.DrivagoDriver,
) (*model.DrivagoUser, string, error) {
	if base == nil {
		return nil, "", apperror.BadRequest(apperror.CodeValidationFailed, "Invalid registration request")
	}

	role, err := s.roles.FindRoleByName(ctx, roleName)
	if err != nil {
		if errors.Is(err, domain.ErrRoleNotFound) {
			return nil, "", apperror.Internal(errors.New("required role '" + roleName + "' is not configured"))
		}
		return nil, "", apperror.Internal(err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(base.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", apperror.Internal(err)
	}

	user := &model.DrivagoUser{
		FirstName:  base.FirstName,
		LastName:   base.LastName,
		Phone:      base.Phone,
		Email:      base.Email,
		Password:   string(hash),
		ProfileUrl: base.ProfileUrl,
		RoleID:     role.ID,
	}
	if err := s.users.CreateRegistration(ctx, user, driver); err != nil {
		var duplicate *domain.DuplicateFieldError
		if errors.As(err, &duplicate) {
			details := map[string]interface{}{}
			if duplicate.Field != "" {
				details[duplicate.Field] = "already registered"
			}
			code := apperror.CodeUserExists
			if duplicate.Field == "license_no" {
				code = apperror.CodeLicenseTaken
			}
			return nil, "", apperror.Conflict(
				code,
				"An account with these details already exists",
			).WithDetails(details)
		}
		return nil, "", apperror.Internal(err)
	}

	return user, role.RoleName, nil
}
