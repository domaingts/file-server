package api

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ConfigProvider interface {
	GetData() ([]byte, error)
}

func configHandler(provider ConfigProvider) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		config, err := provider.GetData()
		if err != nil {
			slog.Error("failed to get config", slog.Any("err", err))
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to get config",
			})
			return
		}

		ctx.Data(http.StatusOK, "application/yaml; charset=utf-8", config)
	}
}
