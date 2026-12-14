package model

import (
	"time"

	"github.com/chetan03/drivago-user/internal/dto"
	"gorm.io/gorm"
)

type DrivagoUser struct {
	ID         uint    `gorm:"primaryKey;autoIncrement" json:"id"`
	FirstName  string  `gorm:"size:100;not null" json:"first_name"`
	LastName   string  `gorm:"size:100" json:"last_name"`
	Phone      *string `gorm:"size:15;uniqueIndex" json:"phone"`
	Email      string  `gorm:"size:255;uniqueIndex;not null" json:"email"`
	Password   *string `gorm:"size:255" json:"-"`
	ProfileUrl string  `gorm:"size:500" json:"profile_url"`

	RoleID uint         `gorm:"not null;index" json:"role_id"`
	Role   *DrivagoRole `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"role,omitempty"`

	ProfileCompletion int  `gorm:"default:0" json:"profile_completion"`
	IsDriverActive    bool `gorm:"default:false" json:"is_driver_active"`
	EmailVerified     bool `gorm:"not null;default:false" json:"email_verified"`
	ProfileCompleted  bool `gorm:"not null;default:false" json:"profile_completed"`

	Driver *DrivagoDriver `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"driver,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DrivagoUser) TableName() string {
	return "drivago_user"
}

func (du *DrivagoUser) ToResponse(roleName string) *dto.DrivagoUserResponse {
	phone := ""
	if du.Phone != nil {
		phone = *du.Phone
	}
	return &dto.DrivagoUserResponse{
		ID:               du.ID,
		FirstName:        du.FirstName,
		LastName:         du.LastName,
		Email:            du.Email,
		Phone:            phone,
		ProfileUrl:       du.ProfileUrl,
		RoleID:           du.RoleID,
		RoleName:         roleName,
		EmailVerified:    du.EmailVerified,
		ProfileCompleted: du.ProfileCompleted,
		CreatedAt:        du.CreatedAt.Format(time.RFC3339),
		UpdatedAt:        du.UpdatedAt.Format(time.RFC3339),
	}
}

func (du *DrivagoUser) ToDriverResponse(roleName string, driver *DrivagoDriver) *dto.DrivagoUserResponse {
	phone := ""
	if du.Phone != nil {
		phone = *du.Phone
	}

	return &dto.DrivagoUserResponse{
		ID:                 du.ID,
		FirstName:          du.FirstName,
		LastName:           du.LastName,
		Email:              du.Email,
		Phone:              phone,
		ProfileUrl:         du.ProfileUrl,
		RoleID:             du.RoleID,
		RoleName:           roleName,
		EmailVerified:      du.EmailVerified,
		ProfileCompleted:   du.ProfileCompleted,
		LicenseNo:          driver.LicenseNo,
		LicenseExpiry:      driver.LicenseExpiry.Format(time.RFC3339),
		IsAvailable:        driver.IsAvailable,
		IsVerified:         driver.IsVerified,
		IsProfileCompleted: driver.IsProfileCompleted,
		AvgRating:          driver.AvgRating,
		TotalTrips:         driver.TotalTrips,
		CreatedAt:          du.CreatedAt.Format(time.RFC3339),
		UpdatedAt:          du.UpdatedAt.Format(time.RFC3339),
	}
}
