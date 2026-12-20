package api

import (
	"context"
	"crypto/sha256"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type UserProvider interface {
	LoadOrCreateUser(ctx context.Context) error
	CheckUser(ctx context.Context, hashKey []byte) (bool, error)
}

type AuthConfig struct {
	Key string
}

type authHandler struct {
	config       AuthConfig
	userProvider UserProvider
}

func NewAuthHandler(config AuthConfig, userProvider UserProvider) *authHandler {
	return &authHandler{
		config:       config,
		userProvider: userProvider,
	}
}

func (a *authHandler) clashMiddleware() gin.HandlersChain {
	return gin.HandlersChain{validateUA("FlClash")}
}

func (a *authHandler) anywhereMiddleware() gin.HandlersChain {
	return gin.HandlersChain{validateUA("Anywhere"), validateCustomHeader("X-Anywhere-Format", "ajson/1")}
}

func (a *authHandler) idMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id := ctx.Param("id")
		if id == "" {
			ctx.AbortWithStatus(http.StatusNotFound)
			return
		}
		actual := sha256.Sum256([]byte(id))
		ok, err := a.userProvider.CheckUser(ctx.Request.Context(), actual[:])
		if err != nil {
			ctx.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		if !ok {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		ctx.Next()
	}
}

func validateUA(snippet string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ua := ctx.GetHeader("User-Agent"); ua == "" || !strings.Contains(ua, snippet) {
			slog.Warn("receive invalid ua", slog.String("want", snippet), slog.String("get", ua))
			ctx.AbortWithStatus(http.StatusNotFound)
			return
		}
		ctx.Next()
	}
}

func validateCustomHeader(header, value string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if header := ctx.GetHeader(header); header != value {
			slog.Warn("invalid custom header checking", slog.String("want", value), slog.String("get", header))
			ctx.AbortWithStatus(http.StatusNotFound)
			return
		}
		ctx.Next()
	}
}
