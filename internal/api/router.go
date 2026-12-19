package api

import "github.com/gin-gonic/gin"

var loopbackTrustedProxyCIDRs = []string{"127.0.0.1/32", "::1/128"}

func newRouterEngine() *gin.Engine {
	router := gin.New()
	_ = router.SetTrustedProxies(loopbackTrustedProxyCIDRs)
	router.RemoteIPHeaders = []string{"X-Forwarded-For"}
	router.Use(gin.Recovery())
	return router
}

func NewRouter(
	clashProvider ConfigProvider,
	anywhereProvider ConfigProvider,
	authConfig AuthConfig,
) *gin.Engine {
	router := newRouterEngine()

	auth := NewAuthHandler(authConfig)

	protected := router.Group("", auth.idMiddleware())

	clash := protected.Group("", auth.clashMiddleware()...)
	clash.GET("/clash/:id", configHandler(clashProvider))

	anywhere := protected.Group("", auth.anywhereMiddleware()...)
	anywhere.GET("/anywhere/:id", configHandler(anywhereProvider))

	return router
}
