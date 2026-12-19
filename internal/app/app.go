package app

import (
	"net/http"

	"github.com/domaingts/file-server/internal/api"
	"github.com/domaingts/file-server/internal/config"
	"github.com/domaingts/file-server/internal/service"
)

type App struct {
	config  *config.Config
	startup *api.Startup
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

func buildReadyHandler(cfg config.Config) http.Handler {
	clashService := service.NewConfigService(cfg.ClashPath)
	anywhereService := service.NewConfigService(cfg.AnywherePath)
	authConfig := appAuthConfig(cfg)
	return api.NewRouter(
		clashService,
		anywhereService,
		authConfig,
	)
}

func appAuthConfig(cfg config.Config) api.AuthConfig {
	return api.AuthConfig{
		Key: cfg.LoginPassword,
	}
}

func (a *App) Close() error {
	return nil
}
