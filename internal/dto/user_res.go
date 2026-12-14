package dto

type DrivagoUserResponse struct {
	ID               uint   `json:"id"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	ProfileUrl       string `json:"profile_url"`
	RoleID           uint   `json:"role_id"`
	UpdatedAt        string `json:"updated_at"`
	CreatedAt        string `json:"created_at"`
	RoleName         string `json:"role_name"`
	EmailVerified    bool   `json:"email_verified"`
	ProfileCompleted bool   `json:"profile_completed"`
}

type SignInResponse struct {
	AccessToken string              `json:"access_token"`
	TokenType   string              `json:"token_type"`
	ExpiresAt   string              `json:"expires_at"`
	ExpiresIn   int64               `json:"expires_in"`
	User        DrivagoUserResponse `json:"user"`
}
