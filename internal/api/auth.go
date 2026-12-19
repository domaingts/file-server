package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AuthConfig struct {
	Key string
}

type authHandler struct {
	config AuthConfig
}

func NewAuthHandler(config AuthConfig) *authHandler {
	return &authHandler{
		config: config,
	}
}

func (a *authHandler) clashMiddleware() gin.HandlersChain {
	return gin.HandlersChain{validateUA("FIClash")}
}

func (a *authHandler) anywhereMiddleware() gin.HandlersChain {
	return gin.HandlersChain{validateUA("Anywhere"), validateCustomHeader("X-Anywhere-Format", "ajson/1")}
}

func (a *authHandler) idMiddleware() gin.HandlerFunc {
	expected := sha256.Sum256([]byte(a.config.Key))
	return func(ctx *gin.Context) {
		actual := sha256.Sum256([]byte(ctx.Param("id")))

		if subtle.ConstantTimeCompare(expected[:], actual[:]) != 1 {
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
