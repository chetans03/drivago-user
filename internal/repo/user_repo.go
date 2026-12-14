package repo

import (
	"context"
	"errors"
	"strings"

	"github.com/chetan03/drivago-user/internal/domain"
	"github.com/chetan03/drivago-user/internal/model"
	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (ur *UserRepo) CreateMinimalUserWithIdentity(ctx context.Context, user *model.DrivagoUser, identity *model.UserAuthIdentity) error {
	if user == nil || identity == nil {
		return errors.New("user and authentication identity are required")
	}
	return ur.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		identity.UserID = user.ID
		return tx.Create(identity).Error
	})
}

func (ur *UserRepo) FindUserByEmail(ctx context.Context, email string) (*model.DrivagoUser, error) {
	var user model.DrivagoUser
	err := ur.db.WithContext(ctx).
		Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(email))).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (ur *UserRepo) FindIdentityByProviderSubject(ctx context.Context, provider, subject string) (*model.UserAuthIdentity, error) {
	var identity model.UserAuthIdentity
	err := ur.db.WithContext(ctx).
		Where("provider = ? AND provider_subject = ?", provider, subject).
		First(&identity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrIdentityNotFound
	}
	if err != nil {
		return nil, err
	}
	return &identity, nil
}

func (ur *UserRepo) FindUserByID(ctx context.Context, id uint) (*model.DrivagoUser, error) {
	var user model.DrivagoUser
	err := ur.db.WithContext(ctx).Preload("Role").First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (ur *UserRepo) FindUserByIDAndRoleAndDriver(ctx context.Context, id uint) (*model.DrivagoUser, error) {
	var user model.DrivagoUser
	err := ur.db.WithContext(ctx).Preload("Role").Preload("Driver").First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (ur *UserRepo) AddIdentity(ctx context.Context, identity *model.UserAuthIdentity) error {
	if identity == nil {
		return errors.New("authentication identity is required")
	}
	return ur.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if identity.Provider == "google" && identity.IsVerified {
			result := tx.Model(&model.DrivagoUser{}).
				Where("id = ?", identity.UserID).
				Update("email_verified", true)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return domain.ErrUserNotFound
			}
		}
		return tx.Create(identity).Error
	})
}

func (ur *UserRepo) UpdateProfile(ctx context.Context, userID uint, patch *model.DrivagoUser) error {
	if patch == nil {
		return errors.New("profile update is required")
	}
	result := ur.db.WithContext(ctx).Model(&model.DrivagoUser{}).
		Where("id = ?", userID).
		Updates(profileUpdateValues(patch))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (ur *UserRepo) CreateDriverForUser(ctx context.Context, driver *model.DrivagoDriver) error {
	if driver == nil {
		return errors.New("driver is required")
	}
	return ur.db.WithContext(ctx).Create(driver).Error
}

func (ur *UserRepo) UpdateProfileAndCreateDriver(ctx context.Context, userID uint, patch *model.DrivagoUser, driver *model.DrivagoDriver) error {
	if patch == nil || driver == nil {
		return errors.New("profile update and driver are required")
	}
	return ur.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.DrivagoUser{}).
			Where("id = ?", userID).
			Updates(profileUpdateValues(patch))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return domain.ErrUserNotFound
		}

		driver.UserID = userID
		return tx.Create(driver).Error
	})
}

func profileUpdateValues(patch *model.DrivagoUser) map[string]interface{} {
	return map[string]interface{}{
		"first_name":        patch.FirstName,
		"last_name":         patch.LastName,
		"phone":             patch.Phone,
		"profile_url":       patch.ProfileUrl,
		"profile_completed": patch.ProfileCompleted,
	}
}
