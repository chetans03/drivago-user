package security

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/chetan03/drivago-user/internal/apperror"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestJWTMiddlewareValidatesAccessTokenAndSetsUserContext(t *testing.T) {
	manager, err := NewJWTManager("0123456789abcdef0123456789abcdef", "test-issuer", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	accessToken, _, err := manager.Issue(42, "driver")
	if err != nil {
		t.Fatal(err)
	}

	recorder := performProtectedRequest(manager, accessToken)
	if recorder.Code != http.StatusOK {
		t.Fatalf("protected request status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var result struct {
		UserID uint   `json:"user_id"`
		Role   string `json:"role"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.UserID != 42 || result.Role != "driver" {
		t.Fatalf("middleware context = %+v; want user 42 with driver role", result)
	}
}

func TestJWTMiddlewareRejectsExpiredToken(t *testing.T) {
	manager, err := NewJWTManager("0123456789abcdef0123456789abcdef", "test-issuer", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	claims := AccessTokenClaims{
		Role: "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "test-issuer",
			Audience:  jwt.ClaimStrings{jwtAudience},
			Subject:   strconv.Itoa(42),
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Minute)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-time.Minute)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(manager.secret)
	if err != nil {
		t.Fatal(err)
	}

	recorder := performProtectedRequest(manager, token)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expired token status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if recorder.Header().Get("WWW-Authenticate") == "" {
		t.Fatal("expired token response did not include WWW-Authenticate")
	}
	var result struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Error.Code != apperror.CodeTokenExpired {
		t.Fatalf("expired token error code = %q; want %q", result.Error.Code, apperror.CodeTokenExpired)
	}
}

func performProtectedRequest(manager *JWTManager, accessToken string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/protected", manager.Middleware(), func(ctx *gin.Context) {
		userID, _ := ctx.Get("user_id")
		role, _ := ctx.Get("role")
		ctx.JSON(http.StatusOK, gin.H{"user_id": userID, "role": role})
	})
	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.Header.Set("Authorization", "Bearer "+accessToken)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}
