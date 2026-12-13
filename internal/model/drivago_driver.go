package model

import (
	"time"

	"gorm.io/gorm"
)

type DrivagoDriver struct {
	ID uint `gorm:"primaryKey;autoIncrement" json:"id"`

	UserID uint        `gorm:"uniqueIndex;not null" json:"user_id"`
	User   DrivagoUser `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user"`

	LicenseNo     string    `gorm:"size:50;uniqueIndex;not null" json:"license_no"`
	LicenseExpiry time.Time `gorm:"not null" json:"license_expiry"`

	IsAvailable        bool `gorm:"default:false;index" json:"is_available"`
	IsVerified         bool `gorm:"default:false" json:"is_verified"`
	IsProfileCompleted bool `gorm:"default:false" json:"is_profile_completed"`

	AvgRating  float64 `gorm:"type:decimal(3,2);default:0.00" json:"avg_rating"`
	TotalTrips int     `gorm:"default:0" json:"total_trips"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DrivagoDriver) TableName() string {
	return "drivago_driver"
}
