package model

import (
	"time"

	"github.com/chetan03/drivago-user/internal/dto"
	"gorm.io/gorm"
)

type DrivagoUser struct {
	ID         uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	FirstName  string `gorm:"size:100;not null" json:"first_name"`
	LastName   string `gorm:"size:100" json:"last_name"`
	Phone      string `gorm:"size:15;uniqueIndex;not null" json:"phone"`
	Email      string `gorm:"size:255;uniqueIndex" json:"email"`
	Password   string `gorm:"size:255;not null" json:"-"`
	ProfileUrl string `gorm:"size:500" json:"profile_url"`

	RoleID uint         `gorm:"not null;index" json:"role_id"`
	Role   *DrivagoRole `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"role,omitempty"`

	ProfileCompletion int  `gorm:"default:0" json:"profile_completion"`
	IsDriverActive    bool `gorm:"default:false" json:"is_driver_active"`

	Driver *DrivagoDriver `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"driver,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DrivagoUser) TableName() string {
	return "drivago_user"
}

func (du *DrivagoUser) ToResponse(roleName string) *dto.DrivagoUserResponse {
	return &dto.DrivagoUserResponse{
		ID:         du.ID,
		FirstName:  du.FirstName,
		LastName:   du.LastName,
		Email:      du.Email,
		Phone:      du.Phone,
		ProfileUrl: du.ProfileUrl,
		RoleID:     du.RoleID,
		RoleName:   roleName,
		CreatedAt:  du.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  du.UpdatedAt.Format(time.RFC3339),
	}
}
