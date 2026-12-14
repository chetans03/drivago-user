package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chetan03/drivago-user/internal/apperror"
	"github.com/chetan03/drivago-user/internal/dto"
	"github.com/chetan03/drivago-user/internal/model"
	"golang.org/x/crypto/bcrypt"
)

type tokenIssuerStub struct {
	userID uint
	role   string
}

func (s *tokenIssuerStub) Issue(userID uint, role string) (string, time.Time, error) {
	s.userID = userID
	s.role = role
	return "signed.access.token", time.Now().Add(time.Minute), nil
}

func TestSignInWithPasswordReturnsTokenForValidCredentials(t *testing.T) {
	user := localUser()
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	password := string(passwordHash)
	user.Password = &password

	users := &authUserRepoStub{user: user, identityByKey: map[string]*model.UserAuthIdentity{}}
	tokens := &tokenIssuerStub{}
	auth, err := NewAuthService(users, &googleVerifierStub{}, tokens)
	if err != nil {
		t.Fatal(err)
	}

	result, err := auth.SignInWithPassword(context.Background(), &dto.SignInPasswordRequest{
		Email:    "  PERSON@EXAMPLE.COM ",
		Password: "correct-password",
	})
	if err != nil {
		t.Fatalf("SignInWithPassword() error = %v", err)
	}
	if result.AccessToken != "signed.access.token" || result.TokenType != "Bearer" {
		t.Fatalf("sign-in response = %+v", result)
	}
	if tokens.userID != user.ID || tokens.role != RoleUser || result.User.ID != user.ID {
		t.Fatalf("issued token for user=%d role=%q; want user=%d role=%q", tokens.userID, tokens.role, user.ID, RoleUser)
	}
}

func TestSignInWithPasswordRejectsInvalidCredentials(t *testing.T) {
	user := localUser()
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	password := string(passwordHash)
	user.Password = &password

	auth, err := NewAuthService(
		&authUserRepoStub{user: user, identityByKey: map[string]*model.UserAuthIdentity{}},
		&googleVerifierStub{},
		&tokenIssuerStub{},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = auth.SignInWithPassword(context.Background(), &dto.SignInPasswordRequest{
		Email:    user.Email,
		Password: "incorrect-password",
	})
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.HTTPStatus != 401 || appErr.Code != apperror.CodeInvalidCredentials {
		t.Fatalf("SignInWithPassword() error = %v; want generic invalid-credentials response", err)
	}
}

func TestSignInWithGoogleRequiresLinkedVerifiedIdentity(t *testing.T) {
	user := localUser()
	users := &authUserRepoStub{
		user: user,
		identityByKey: map[string]*model.UserAuthIdentity{
			"google:google-subject": {
				UserID:          user.ID,
				Provider:        authProviderGoogle,
				ProviderSubject: "google-subject",
				IsVerified:      true,
			},
		},
	}
	tokens := &tokenIssuerStub{}
	auth, err := NewAuthService(users, &googleVerifierStub{claims: verifiedClaims()}, tokens)
	if err != nil {
		t.Fatal(err)
	}

	result, err := auth.SignInWithGoogle(context.Background(), "google-id-token")
	if err != nil {
		t.Fatalf("SignInWithGoogle() error = %v", err)
	}
	if result.User.ID != user.ID || tokens.userID != user.ID || tokens.role != RoleUser {
		t.Fatalf("Google sign-in result = %+v; issued token = user %d role %q", result, tokens.userID, tokens.role)
	}

	auth, err = NewAuthService(
		&authUserRepoStub{user: user, identityByKey: map[string]*model.UserAuthIdentity{}},
		&googleVerifierStub{claims: verifiedClaims()},
		&tokenIssuerStub{},
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = auth.SignInWithGoogle(context.Background(), "google-id-token")
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.HTTPStatus != 401 || appErr.Code != apperror.CodeInvalidCredentials {
		t.Fatalf("unlinked Google sign-in error = %v; want generic invalid-credentials response", err)
	}
}
