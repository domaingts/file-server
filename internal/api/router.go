package api

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

var loopbackTrustedProxyCIDRs = []string{"127.0.0.1/32", "::1/128"}

func newRouterEngine() *gin.Engine {
	router := gin.New()
	_ = router.SetTrustedProxies(loopbackTrustedProxyCIDRs)
	router.RemoteIPHeaders = []string{"X-Forwarded-For"}
	router.Use(maskedLogger(), gin.Recovery())
	return router
}

func NewRouter(
	useProvider UserProvider,
	clashProvider ConfigProvider,
	anywhereProvider ConfigProvider,
	authConfig AuthConfig,
) *gin.Engine {
	router := newRouterEngine()

	auth := NewAuthHandler(authConfig, useProvider)

	protected := router.Group("", auth.idMiddleware())

	clash := protected.Group("", auth.clashMiddleware()...)
	clash.GET("/clash/:id", configHandler(clashProvider))

	anywhere := protected.Group("", auth.anywhereMiddleware()...)
	anywhere.GET("/anywhere/:id", configHandler(anywhereProvider))

	return router
}

func maskedLogger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		path := ctx.FullPath()

		ctx.Next()

		slog.Info("http request",
			"status", ctx.Writer.Status(),
			"method", ctx.Request.Method,
			"path", path,
			"latency", time.Since(start),
			"ip", ctx.ClientIP(),
		)
	}
}
