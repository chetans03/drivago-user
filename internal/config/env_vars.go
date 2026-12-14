package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type EnvVars struct {
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	DBSSLMode      string
	GoogleClientID string
	JWTSecret      string
	dsn            string
	Port           string
}

var envVars *EnvVars

func LoadEnvVars() error {
	envVars = &EnvVars{
		DBHost:         os.Getenv("DB_HOST"),
		DBPort:         os.Getenv("DB_PORT"),
		DBUser:         os.Getenv("DB_USER"),
		DBPassword:     os.Getenv("DB_PASSWORD"),
		DBName:         os.Getenv("DB_NAME"),
		DBSSLMode:      getEnv("DB_SSLMODE", "require"),
		GoogleClientID: os.Getenv("GOOGLE_CLIENT_ID"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		Port:           getEnv("APP_PORT", "8080"),
	}
	if err := validateEnvs(); err != nil {
		return err
	}

	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(envVars.DBUser, envVars.DBPassword),
		Host:   net.JoinHostPort(envVars.DBHost, envVars.DBPort),
		Path:   "/" + envVars.DBName,
	}
	query := dsn.Query()
	query.Set("sslmode", envVars.DBSSLMode)
	dsn.RawQuery = query.Encode()
	envVars.dsn = dsn.String()

	return nil
}

func GetGoogleClientID() string {
	if envVars == nil {
		return os.Getenv("GOOGLE_CLIENT_ID")
	}
	return envVars.GoogleClientID
}

func GetJWTSecret() string {
	if envVars == nil {
		return os.Getenv("JWT_SECRET")
	}
	return envVars.JWTSecret
}

func validateEnvs() error {
	required := []string{
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSLMODE",
		"PORT",
		"JWT_SECRET",
	}

	var missing []string
	for _, name := range required {
		value := envValue(name)
		if strings.TrimSpace(value) == "" {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing or empty required environment variables: %s", strings.Join(missing, ", "))
	}
	if len(envVars.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 bytes")
	}

	port, err := strconv.Atoi(envVars.DBPort)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("DB_PORT must be a valid TCP port")
	}
	port, err = strconv.Atoi(envVars.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("PORT must be a valid TCP port")
	}

	switch envVars.DBSSLMode {
	case "disable", "require", "verify-ca", "verify-full":
	default:
		return fmt.Errorf("DB_SSLMODE must be one of disable, require, verify-ca, verify-full")
	}

	return nil
}

func envValue(name string) string {
	switch name {
	case "DB_HOST":
		return envVars.DBHost
	case "DB_PORT":
		return envVars.DBPort
	case "DB_USER":
		return envVars.DBUser
	case "DB_PASSWORD":
		return envVars.DBPassword
	case "DB_NAME":
		return envVars.DBName
	case "DB_SSLMODE":
		return envVars.DBSSLMode
	case "PORT":
		return envVars.Port
	case "JWT_SECRET":
		return envVars.JWTSecret
	default:
		return ""
	}
}

func getEnv(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
