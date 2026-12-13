package repo

import (
	"context"
	"errors"

	"github.com/chetan03/drivago-user/internal/domain"
	"github.com/chetan03/drivago-user/internal/model"
	"gorm.io/gorm"
)

type RoleRepo struct {
	db *gorm.DB
}

func NewRoleRepo(db *gorm.DB) *RoleRepo {
	return &RoleRepo{
		db: db,
	}
}

func (rr *RoleRepo) FindRoleByName(ctx context.Context, name string) (*model.DrivagoRole, error) {
	var role model.DrivagoRole
	err := rr.db.WithContext(ctx).
		Where("role_name = ?", name).
		First(&role).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrRoleNotFound
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}
