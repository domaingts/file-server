package app

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/domaingts/file-server/internal/api"
	"github.com/domaingts/file-server/internal/config"
	"github.com/domaingts/file-server/internal/service"
)

type App struct {
	config  *config.Config
	startup *api.Startup

	db *sql.DB
}

func New() (*App, error) {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return nil, err
	}
	return NewWithConfig(cfg)
}

func NewWithConfig(cfg *config.Config) (*App, error) {
	return &App{
		config:  cfg,
		startup: api.NewStartup(),
	}, nil
}

func buildReadyHandler(cfg config.Config, db *sql.DB) http.Handler {
	userSerivce := service.NewUserService(db)
	_ = userSerivce.LoadOrCreateUser(context.Background())
	clashService := service.NewConfigService(cfg.ClashPath)
	anywhereService := service.NewConfigService(cfg.AnywherePath)
	authConfig := appAuthConfig(cfg)
	return api.NewRouter(
		userSerivce,
		clashService,
		anywhereService,
		authConfig,
	)
}

func appAuthConfig(_ config.Config) api.AuthConfig {
	return api.AuthConfig{}
}

func (a *App) Close() error {
	err := a.db.Close()
	if err != nil {
		return err
	}
	return nil
}
