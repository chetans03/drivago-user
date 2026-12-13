package model

import (
	"time"

	"gorm.io/gorm"
)

type DrivagoRole struct {
	ID       uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleName string `gorm:"size:50;uniqueIndex;not null" json:"role_name"`

	IsDeleted     bool `gorm:"default:false;index" json:"is_deleted"`
	IsDeactivated bool `gorm:"default:false" json:"is_deactivated"`

	CreatedByID *uint        `gorm:"index" json:"created_by_id,omitempty"`
	CreatedBy   *DrivagoUser `gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"created_by,omitempty"`

	MoreData string `gorm:"type:jsonb" json:"more_data,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DrivagoRole) TableName() string {
	return "drivago_role"
}
