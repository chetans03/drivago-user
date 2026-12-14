package security

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/chetan03/drivago-user/internal/domain"
	"google.golang.org/api/idtoken"
)

type GoogleIDTokenVerifier struct {
	audience string
}

func NewGoogleIDTokenVerifier(audience string) *GoogleIDTokenVerifier {
	return &GoogleIDTokenVerifier{audience: strings.TrimSpace(audience)}
}

func (v *GoogleIDTokenVerifier) Verify(ctx context.Context, token string) (*domain.GoogleIdentity, error) {
	if v == nil || v.audience == "" {
		return nil, domain.ErrGoogleVerifierNotConfigured
	}

	payload, err := idtoken.Validate(ctx, token, v.audience)
	if err != nil {
		return nil, fmt.Errorf("validate Google ID token: %w", err)
	}
	if payload == nil {
		return nil, errors.New("Google ID token has no payload")
	}

	subject, ok := payload.Claims["sub"].(string)
	if !ok || strings.TrimSpace(subject) == "" {
		return nil, errors.New("Google ID token has no subject")
	}
	email, ok := payload.Claims["email"].(string)
	if !ok || strings.TrimSpace(email) == "" {
		return nil, errors.New("Google ID token has no email")
	}
	emailVerified, ok := payload.Claims["email_verified"].(bool)
	if !ok {
		return nil, errors.New("Google ID token has no email verification claim")
	}

	return &domain.GoogleIdentity{
		Subject:       subject,
		Email:         email,
		EmailVerified: emailVerified,
	}, nil
}
