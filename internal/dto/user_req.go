package dto

import "time"

type RegisterPasswordRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type SignInPasswordRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,max=72"`
}

type RegisterDriverPasswordRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type GoogleAuthRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

type CompleteProfileRequest struct {
	FirstName  string `json:"first_name" binding:"required,min=1,max=100"`
	LastName   string `json:"last_name" binding:"omitempty,max=100"`
	Phone      string `json:"phone" binding:"required,min=10,max=15"`
	ProfileUrl string `json:"profile_url" binding:"omitempty,url"`
}

type CompleteDriverProfileRequest struct {
	FirstName     string    `json:"first_name" binding:"required,min=1,max=100"`
	LastName      string    `json:"last_name" binding:"omitempty,max=100"`
	Phone         string    `json:"phone" binding:"required,min=10,max=15"`
	ProfileUrl    string    `json:"profile_url" binding:"omitempty,url"`
	LicenseNo     string    `json:"license_no" binding:"required,max=50"`
	LicenseExpiry time.Time `json:"license_expiry" binding:"required"`
}
