package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chetan03/drivago-user/internal/apperror"
	"github.com/chetan03/drivago-user/internal/domain"
	"github.com/chetan03/drivago-user/internal/dto"
	"github.com/chetan03/drivago-user/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
)

type authUserRepoStub struct {
	user              *model.DrivagoUser
	identityByKey     map[string]*model.UserAuthIdentity
	addedIdentity     *model.UserAuthIdentity
	createCalls       int
	addIdentityCall   int
	updateCalls       int
	driverUpdateCalls int
	driverUpdateErr   error
}

func (r *authUserRepoStub) CreateMinimalUserWithIdentity(_ context.Context, user *model.DrivagoUser, identity *model.UserAuthIdentity) error {
	r.createCalls++
	user.ID = 42
	identity.UserID = user.ID
	return nil
}

func (r *authUserRepoStub) FindUserByEmail(context.Context, string) (*model.DrivagoUser, error) {
	if r.user == nil {
		return nil, domain.ErrUserNotFound
	}
	return r.user, nil
}

func (r *authUserRepoStub) FindUserByID(context.Context, uint) (*model.DrivagoUser, error) {
	if r.user == nil {
		return nil, domain.ErrUserNotFound
	}
	return r.user, nil
}

func (r *authUserRepoStub) FindIdentityByProviderSubject(_ context.Context, provider, subject string) (*model.UserAuthIdentity, error) {
	identity, ok := r.identityByKey[provider+":"+subject]
	if !ok {
		return nil, domain.ErrIdentityNotFound
	}
	return identity, nil
}

func (r *authUserRepoStub) AddIdentity(_ context.Context, identity *model.UserAuthIdentity) error {
	r.addIdentityCall++
	r.addedIdentity = identity
	return nil
}

func (r *authUserRepoStub) UpdateProfile(context.Context, uint, *model.DrivagoUser) error {
	r.updateCalls++
	return nil
}

func (r *authUserRepoStub) UpdateProfileAndCreateDriver(context.Context, uint, *model.DrivagoUser, *model.DrivagoDriver) error {
	r.driverUpdateCalls++
	return r.driverUpdateErr
}

type authRoleRepoStub struct {
	role *model.DrivagoRole
}

func (r *authRoleRepoStub) FindRoleByName(_ context.Context, name string) (*model.DrivagoRole, error) {
	if r.role == nil {
		return nil, domain.ErrRoleNotFound
	}
	role := *r.role
	role.RoleName = name
	return &role, nil
}

type googleVerifierStub struct {
	claims *domain.GoogleIdentity
	err    error
}

func (v *googleVerifierStub) Verify(context.Context, string) (*domain.GoogleIdentity, error) {
	return v.claims, v.err
}

func TestRegisterWithGoogleRejectsUnverifiedEmail(t *testing.T) {
	users := &authUserRepoStub{identityByKey: map[string]*model.UserAuthIdentity{}}
	svc := NewUserService(
		users,
		&authRoleRepoStub{role: &model.DrivagoRole{ID: 2}},
		&googleVerifierStub{claims: &domain.GoogleIdentity{
			Subject: "google-subject",
			Email:   "person@example.com",
		}},
	)

	_, err := svc.RegisterWithGoogle(context.Background(), "id-token")
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperror.CodeOAuthEmailUnverified {
		t.Fatalf("RegisterWithGoogle() error = %v; want unverified-email error", err)
	}
	if users.createCalls != 0 || users.addIdentityCall != 0 {
		t.Fatalf("unverified account touched persistence: create=%d add=%d", users.createCalls, users.addIdentityCall)
	}
}

func TestRegisterWithGoogleRejectsUnverifiedLocalIdentity(t *testing.T) {
	user := localUser()
	users := &authUserRepoStub{
		user:          user,
		identityByKey: map[string]*model.UserAuthIdentity{"local:person@example.com": {UserID: user.ID, Provider: authProviderLocal, IsVerified: false}},
	}
	svc := NewUserService(
		users,
		&authRoleRepoStub{role: &model.DrivagoRole{ID: 2}},
		&googleVerifierStub{claims: verifiedClaims()},
	)

	_, err := svc.RegisterWithGoogle(context.Background(), "id-token")
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.HTTPStatus != 409 {
		t.Fatalf("RegisterWithGoogle() error = %v; want account-link conflict", err)
	}
	if users.createCalls != 0 || users.addIdentityCall != 0 {
		t.Fatalf("unverified local account was linked: create=%d add=%d", users.createCalls, users.addIdentityCall)
	}
}

func TestRegisterWithGoogleLinksVerifiedLocalIdentity(t *testing.T) {
	user := localUser()
	users := &authUserRepoStub{
		user:          user,
		identityByKey: map[string]*model.UserAuthIdentity{"local:person@example.com": {UserID: user.ID, Provider: authProviderLocal, IsVerified: true}},
	}
	svc := NewUserService(
		users,
		&authRoleRepoStub{role: &model.DrivagoRole{ID: 2}},
		&googleVerifierStub{claims: verifiedClaims()},
	)

	result, err := svc.RegisterWithGoogleResult(context.Background(), "id-token")
	if err != nil {
		t.Fatalf("RegisterWithGoogleResult() error = %v", err)
	}
	if result.Created || result.User.ID != user.ID {
		t.Fatalf("result = %+v; want existing user and Created=false", result)
	}
	if users.createCalls != 0 || users.addIdentityCall != 1 {
		t.Fatalf("link operation counts: create=%d add=%d; want 0 and 1", users.createCalls, users.addIdentityCall)
	}
	if users.addedIdentity.Provider != authProviderGoogle || !users.addedIdentity.IsVerified {
		t.Fatalf("added identity = %+v; want verified Google identity", users.addedIdentity)
	}
}

func TestCompleteDriverProfileUsesAtomicRepositoryOperation(t *testing.T) {
	user := localUser()
	user.Role.RoleName = RoleDriver
	users := &authUserRepoStub{
		user:            user,
		identityByKey:   map[string]*model.UserAuthIdentity{},
		driverUpdateErr: &pgconn.PgError{Code: "23505", Message: "duplicate license_no"},
	}
	svc := NewUserService(users, &authRoleRepoStub{role: &model.DrivagoRole{ID: user.RoleID}}, &googleVerifierStub{})
	err := svc.CompleteDriverProfile(context.Background(), user.ID, &dto.CompleteDriverProfileRequest{
		FirstName:     "Driver",
		Phone:         "1234567890",
		LicenseNo:     "existing-license",
		LicenseExpiry: time.Now().Add(time.Hour),
	})
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperror.CodeLicenseTaken {
		t.Fatalf("CompleteDriverProfile() error = %v; want license conflict", err)
	}
	if users.driverUpdateCalls != 1 || users.updateCalls != 0 {
		t.Fatalf("profile writes: atomic=%d separate=%d; want one atomic write only", users.driverUpdateCalls, users.updateCalls)
	}
}

func localUser() *model.DrivagoUser {
	password := "bcrypt-hash"
	return &model.DrivagoUser{
		ID:            7,
		Email:         "person@example.com",
		Password:      &password,
		Role:          &model.DrivagoRole{ID: 2, RoleName: RoleUser},
		EmailVerified: true,
	}
}

func verifiedClaims() *domain.GoogleIdentity {
	return &domain.GoogleIdentity{
		Subject:       "google-subject",
		Email:         "person@example.com",
		EmailVerified: true,
	}
}

var _ UserRepository = (*authUserRepoStub)(nil)
var _ RoleRepository = (*authRoleRepoStub)(nil)
var _ GoogleVerifier = (*googleVerifierStub)(nil)
