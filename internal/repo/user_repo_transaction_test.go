package repo

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/chetan03/drivago-user/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestCreateMinimalUserWithIdentityRollsBackOnIdentityFailure(t *testing.T) {
	repository, mock, cleanup := newMockUserRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "drivago_user"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(101))
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "user_auth_identities"`)).
		WillReturnError(&pgconn.PgError{Code: "23505", Message: "duplicate provider subject"})
	mock.ExpectRollback()

	err := repository.CreateMinimalUserWithIdentity(
		context.Background(),
		&model.DrivagoUser{Email: "person@example.com"},
		&model.UserAuthIdentity{Provider: "google", ProviderSubject: "duplicate-subject"},
	)
	if err == nil {
		t.Fatal("CreateMinimalUserWithIdentity() error = nil; want identity insert error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet database expectations: %v", err)
	}
}

func TestUpdateProfileAndCreateDriverRollsBackOnDriverFailure(t *testing.T) {
	repository, mock, cleanup := newMockUserRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "drivago_user" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "drivago_driver"`)).
		WillReturnError(&pgconn.PgError{Code: "23505", Message: "duplicate license_no"})
	mock.ExpectRollback()

	phone := "1234567890"
	err := repository.UpdateProfileAndCreateDriver(
		context.Background(),
		101,
		&model.DrivagoUser{FirstName: "Driver", Phone: &phone, ProfileCompleted: true},
		&model.DrivagoDriver{LicenseNo: "duplicate-license"},
	)
	if err == nil {
		t.Fatal("UpdateProfileAndCreateDriver() error = nil; want driver insert error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet database expectations: %v", err)
	}
}

func newMockUserRepo(t *testing.T) (*UserRepo, sqlmock.Sqlmock, func()) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	if err != nil {
		_ = sqlDB.Close()
		t.Fatalf("open GORM mock: %v", err)
	}
	return NewUserRepo(db), mock, func() {
		_ = sqlDB.Close()
	}
}
