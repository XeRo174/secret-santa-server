package bootstrap

import (
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

func SetupGin(env *Variables) *gin.Engine {
	if env.IsProduction {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(slogMiddleware())
	r.Use(logUnknownRoutes())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Split(env.AllowedOrigins, ", "), // your frontend
		AllowMethods:     strings.Split(env.AllowedMethods, ", "),
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour, // cache preflight response
	}))

	if env.TrustedProxy != "" {
		if err := r.SetTrustedProxies(strings.Split(env.TrustedProxy, ",")); err != nil {
			slog.Error("Ошибка установки прокси", "err", err)
			panic(err)
		}
	}
	return r
}

func slogMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
		slog.Info("HTTP",
			"method", ctx.Request.Method,
			"path", ctx.Request.URL.Path,
			"status", ctx.Writer.Status(),
			"ip", ctx.ClientIP(),
		)
	}
}

func logUnknownRoutes() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
		if ctx.Writer.Status() == http.StatusNotFound {
			slog.Warn("Неизвестный маршрут",
				"method", ctx.Request.Method,
				"path", fmt.Sprintf("%s %s", ctx.Request.Method, ctx.Request.URL.Path),
			)
		}

	}
}
