package model

import "time"

type UserAuthIdentity struct {
	ID              uint   `gorm:"primaryKey" json:"id"`
	UserID          uint   `gorm:"not null;index" json:"user_id"`
	Provider        string `gorm:"size:32;not null;uniqueIndex:idx_provider_subject,priority:1" json:"provider"`
	ProviderSubject string `gorm:"size:255;not null;uniqueIndex:idx_provider_subject,priority:2" json:"provider_subject"`
	EmailClaim      string `gorm:"size:255" json:"email_claim"`
	IsVerified      bool   `gorm:"not null;default:false" json:"is_verified"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	User            DrivagoUser `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

func (UserAuthIdentity) TableName() string {
	return "user_auth_identities"
}
