package repo

import (
	"context"
	"errors"
	"strings"

	"github.com/chetan03/drivago-user/internal/domain"
	"github.com/chetan03/drivago-user/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{
		db: db,
	}
}

func (ur *UserRepo) CreateRegistration(ctx context.Context, user *model.DrivagoUser, driver *model.DrivagoDriver) error {
	err := ur.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		if driver != nil {
			driver.UserID = user.ID
			if err := tx.Create(driver).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return translateRegistrationError(err)
}

func translateRegistrationError(err error) error {
	if err == nil {
		return nil
	}

	var postgresErr *pgconn.PgError
	if errors.As(err, &postgresErr) && postgresErr.Code == "23505" {
		field := duplicateField(postgresErr.ConstraintName, postgresErr.Detail)
		return &domain.DuplicateFieldError{Field: field}
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return &domain.DuplicateFieldError{}
	}
	return err
}

func duplicateField(constraint, detail string) string {
	for _, field := range []string{"email", "phone", "license_no"} {
		if strings.Contains(strings.ToLower(constraint), field) ||
			strings.Contains(strings.ToLower(detail), "("+field+")") {
			return field
		}
	}
	return ""
}
