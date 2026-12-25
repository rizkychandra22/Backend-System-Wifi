package middlewares

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORS allows the SPA to call the API with bearer authorization headers.
// Keep this aligned with the current frontend deployment, which may use
// Cloudflare Pages preview domains as well as the production domain.
func CORS() gin.HandlerFunc {
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{
		"Origin",
		"Content-Length",
		"Content-Type",
		"Accept",
		"Authorization",
		"X-Request-ID",
	}
	config.ExposeHeaders = []string{"X-Request-ID"}
	return cors.New(config)
}
