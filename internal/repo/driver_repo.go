package repo

import (
	"context"
	"errors"

	"github.com/chetan03/drivago-user/internal/domain"
	"github.com/chetan03/drivago-user/internal/model"
	"gorm.io/gorm"
)

type DriverRepo struct {
	db *gorm.DB
}

func NewDriverRepo(db *gorm.DB) *DriverRepo {
	return &DriverRepo{db: db}
}

func (dr *DriverRepo) Create(ctx context.Context, driver *model.DrivagoDriver) error {
	if driver == nil {
		return errors.New("driver is required")
	}
	return dr.db.WithContext(ctx).Create(driver).Error
}

func (dr *DriverRepo) FindByUserID(ctx context.Context, userID uint) (*model.DrivagoDriver, error) {
	var driver model.DrivagoDriver
	err := dr.db.WithContext(ctx).Where("user_id = ?", userID).First(&driver).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrDriverNotFound
	}
	if err != nil {
		return nil, err
	}
	return &driver, nil
}
