package dto

import "time"

type BaseRegistration struct {
	FirstName  string `json:"first_name" binding:"required,min=1,max=100"`
	LastName   string `json:"last_name"  binding:"omitempty,max=100"`
	Phone      string `json:"phone"      binding:"required,min=10,max=15"`
	Email      string `json:"email"      binding:"required,email"`
	Password   string `json:"password"   binding:"required,min=8,max=72"`
	ProfileUrl string `json:"profile_url" binding:"omitempty,url"`
}

type DrivagoUserDTO struct {
	BaseRegistration
}

type RegisterDriverRequest struct {
	BaseRegistration
	LicenseNo     string    `json:"license_no"     binding:"required,max=50" validate:"required"`
	LicenseExpiry time.Time `json:"license_expiry" binding:"required"`
}
