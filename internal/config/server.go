package config

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type AppServer struct {
	server *http.Server
}

func NewServer(routers *gin.Engine) *AppServer {
	return &AppServer{
		server: &http.Server{
			Addr:              ":" + envVars.Port,
			Handler:           routers,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
			MaxHeaderBytes:    1 << 20,
		},
	}
}

func (as *AppServer) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- as.server.ListenAndServe()
	}()

	Logger.WithField("address", as.server.Addr).Info("HTTP server started")
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := as.server.Shutdown(shutdownCtx); err != nil {
			if closeErr := as.server.Close(); closeErr != nil {
				return fmt.Errorf("shutdown HTTP server: %w (force close: %v)", err, closeErr)
			}
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
		if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP during shutdown: %w", err)
		}
		Logger.Info("HTTP server stopped")
		return nil
	}
}
