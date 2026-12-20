package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/domaingts/file-server/internal/repository"
)

func (a *App) Initialize(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	db, err := repository.InitDB(ctx, a.config.DBPath)
	if err != nil {
		return err
	}
	a.db = db
	handler := buildReadyHandler(*a.config, db)
	a.startup.ActivateReady(handler)
	return nil
}

func (a *App) RunContext(ctx context.Context) error {
	listener, err := net.Listen("tcp", a.config.ListenAddress())
	if err != nil {
		return err
	}
	server := NewHTTPServer(*a.config, a.startup)
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- server.Serve(listener)
	}()

	err = a.Initialize(ctx)
	if err != nil {
		closeErr := server.Close()
		<-serverDone
		return errors.Join(err, closeErr)
	}

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown startup HTTP: %w", err)
		}
		return nil
	case <-serverDone:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
