// internal/apperror/codes.go
package apperror

const (
	CodeInvalidCredentials = "INVALID_CREDENTIALS"
	CodeTokenExpired       = "TOKEN_EXPIRED"
	CodeUnauthorized       = "UNAUTHORIZED"

	CodeUserNotFound = "USER_NOT_FOUND"
	CodeUserExists   = "USER_ALREADY_EXISTS"
	CodePhoneTaken   = "PHONE_ALREADY_REGISTERED"

	CodeDriverNotFound        = "DRIVER_NOT_FOUND"
	CodeDriverUnavailable     = "DRIVER_NOT_AVAILABLE"
	CodeLicenseExpired        = "LICENSE_EXPIRED"
	CodeLicenseTaken          = "LICENSE_ALREADY_REGISTERED"
	CodeDriverAlreadyVerified = "DRIVER_ALREADY_VERIFIED"

	CodeBookingNotFound = "BOOKING_NOT_FOUND"
	CodeBookingConflict = "BOOKING_ALREADY_ASSIGNED"

	CodeValidationFailed     = "VALIDATION_FAILED"
	CodeOAuthInvalid         = "OAUTH_INVALID"
	CodeOAuthEmailUnverified = "OAUTH_EMAIL_UNVERIFIED"
	CodeInternal             = "INTERNAL_ERROR"
	CodeNotFound             = "RESOURCE_NOT_FOUND"
)
