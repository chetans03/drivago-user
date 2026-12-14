package domain

import "errors"

var (
	ErrRoleNotFound                = errors.New("role not found")
	ErrUserNotFound                = errors.New("user not found")
	ErrIdentityNotFound            = errors.New("authentication identity not found")
	ErrDriverNotFound              = errors.New("driver not found")
	ErrGoogleVerifierNotConfigured = errors.New("Google token verification is not configured")
)

type GoogleIdentity struct {
	Subject       string
	Email         string
	EmailVerified bool
}
