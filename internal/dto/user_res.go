package dto

type DrivagoUserResponse struct {
	ID                 uint    `json:"id"`
	FirstName          string  `json:"first_name"`
	LastName           string  `json:"last_name"`
	Email              string  `json:"email"`
	Phone              string  `json:"phone"`
	ProfileUrl         string  `json:"profile_url"`
	RoleID             uint    `json:"role_id"`
	UpdatedAt          string  `json:"updated_at"`
	CreatedAt          string  `json:"created_at"`
	RoleName           string  `json:"role_name"`
	EmailVerified      bool    `json:"email_verified"`
	ProfileCompleted   bool    `json:"profile_completed"`
	LicenseNo          string  `json:"license_no,omitempty"`
	LicenseExpiry      string  `json:"license_expiry,omitempty"`
	IsAvailable        bool    `json:"is_available,omitempty"`
	IsVerified         bool    `json:"is_verified,omitempty"`
	IsProfileCompleted bool    `json:"is_profile_completed,omitempty"`
	AvgRating          float64 `json:"avg_rating,omitempty"`
	TotalTrips         int     `json:"total_trips,omitempty"`
}

type SignInResponse struct {
	AccessToken string              `json:"access_token"`
	TokenType   string              `json:"token_type"`
	ExpiresAt   string              `json:"expires_at"`
	ExpiresIn   int64               `json:"expires_in"`
	User        DrivagoUserResponse `json:"user"`
}
