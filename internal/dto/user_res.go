package dto

import "time"

type DrivagoUserResponse struct {
	ID         uint   `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	ProfileUrl string `json:"profile_url"`
	RoleID     uint   `json:"role_id"`
	UpdatedAt  string `json:"updated_at"`
	CreatedAt  string `json:"created_at"`
	RoleName   string `json:"role_name"`
}

type DriverResponse struct {
	ID            uint                `json:"id"`
	UserID        uint                `json:"user_id"`
	User          DrivagoUserResponse `json:"user"`
	LicenseNo     string              `json:"license_no"`
	LicenseExpiry time.Time           `json:"license_expiry"`
	IsAvailable   bool                `json:"is_available"`
	IsVerified    bool                `json:"is_verified"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
}
