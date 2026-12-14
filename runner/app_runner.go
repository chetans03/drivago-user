package runner

import (
	"context"
	"fmt"

	"github.com/chetan03/drivago-user/api/route"
	"github.com/chetan03/drivago-user/internal/config"
)

func RunApplication(ctx context.Context) error {
	if err := config.InitializeLogging(); err != nil {
		return fmt.Errorf("initialize logging: %w", err)
	}
	config.Logger.Info("starting application")

	if err := config.LoadEnvVars(); err != nil {
		config.Logger.WithError(err).Error("load configuration")
		return fmt.Errorf("load configuration: %w", err)
	}

	if err := config.InitializeDatabase(); err != nil {
		config.Logger.WithError(err).Error("initialize database")
		return fmt.Errorf("initialize database: %w", err)
	}

	defer func() {
		if err := config.CloseDatabase(); err != nil {
			config.Logger.WithError(err).Error("close database")
		}
	}()

	router := route.NewRoute()
	if err := route.RegisterRoute(router); err != nil {
		return fmt.Errorf("register routes: %w", err)
	}
	srv := config.NewServer(router)
	if err := srv.Run(ctx); err != nil {
		return fmt.Errorf("run HTTP server: %w", err)
	}
	return nil
}
