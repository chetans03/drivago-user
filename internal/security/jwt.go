package security

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/chetan03/drivago-user/internal/apperror"
	"github.com/chetan03/drivago-user/internal/response"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AccessTokenClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

const jwtAudience = "drivago-api"

func NewJWTManager(secret, issuer string, ttl time.Duration) (*JWTManager, error) {
	if len(strings.TrimSpace(secret)) < 32 {
		return nil, errors.New("JWT signing secret must be at least 32 bytes")
	}
	if strings.TrimSpace(issuer) == "" {
		return nil, errors.New("JWT issuer is required")
	}
	if ttl <= 0 {
		return nil, errors.New("JWT lifetime must be positive")
	}
	return &JWTManager{
		secret: []byte(secret),
		issuer: issuer,
		ttl:    ttl,
	}, nil
}

func (m *JWTManager) Issue(userID uint, role string) (string, time.Time, error) {
	if m == nil {
		return "", time.Time{}, errors.New("JWT manager is not configured")
	}
	if userID == 0 || strings.TrimSpace(role) == "" {
		return "", time.Time{}, errors.New("user ID and role are required for an access token")
	}

	now := time.Now().UTC()
	expiresAt := now.Add(m.ttl)
	claims := AccessTokenClaims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Audience:  jwt.ClaimStrings{jwtAudience},
			Subject:   strconv.FormatUint(uint64(userID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return signed, expiresAt, nil
}

func (m *JWTManager) Middleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		parts := strings.Fields(ctx.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			abortUnauthorized(ctx, apperror.CodeUnauthorized, "A bearer access token is required")
			return
		}

		claims := &AccessTokenClaims{}
		token, err := jwt.ParseWithClaims(
			parts[1],
			claims,
			func(token *jwt.Token) (interface{}, error) {
				if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
					return nil, fmt.Errorf("unexpected signing method %q", token.Method.Alg())
				}
				return m.secret, nil
			},
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(m.issuer),
			jwt.WithAudience(jwtAudience),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
		)
		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				abortUnauthorized(ctx, apperror.CodeTokenExpired, "Access token has expired")
				return
			}
			abortUnauthorized(ctx, apperror.CodeUnauthorized, "Access token is invalid")
			return
		}
		if token == nil || !token.Valid {
			abortUnauthorized(ctx, apperror.CodeUnauthorized, "Access token is invalid")
			return
		}

		userID, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil || userID == 0 || userID > uint64(^uint(0)) || strings.TrimSpace(claims.Role) == "" {
			abortUnauthorized(ctx, apperror.CodeUnauthorized, "Access token is invalid")
			return
		}

		ctx.Set("user_id", uint(userID))
		ctx.Set("role", claims.Role)
		ctx.Next()
	}
}

func abortUnauthorized(ctx *gin.Context, code, message string) {
	ctx.Header("WWW-Authenticate", `Bearer realm="api"`)
	response.Fail(ctx, apperror.Unauthorized(code, message))
	ctx.Abort()
}
