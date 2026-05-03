package bootstrap

import (
	"context"
	"github.com/sethvargo/go-envconfig"
	"log/slog"
)

type Variables struct {
	IsProduction   bool   `env:"IS_PRODUCTION"`
	ContextTimeout int    `env:"CONTEXT_TIMEOUT"`
	ServerAddress  string `env:"SERVER_ADDRESS"`
	LogName        string `env:"LOG_NAME"`
	IsSecure       bool   `env:"IS_SECURE"`
	CookieDomain   string `env:"COOKIE_DOMAIN"`
	TrustedProxy   string `env:"TRUSTED_PROXY"`
	FileUploadPath string `env:"FILE_UPLOAD_PATH"`

	DatabaseType string `env:"DATABASE_TYPE"`
	DatabaseFile string `env:"DATABASE_FILE"`
	DatabaseHost string `env:"DATABASE_HOST"`
	DatabasePort string `env:"DATABASE_PORT"`
	DatabaseUser string `env:"DATABASE_USER"`
	DatabasePass string `env:"DATABASE_PASS"`
	DatabaseName string `env:"DATABASE_NAME"`

	JWTSecret      string `env:"JWT_SECRET"`
	JWTRefreshDays string `env:"JWT_REFRESH_DAYS"`
	Realm          string `env:"REALM"`

	TGBotUse   bool   `env:"TG_BOT_USE"`
	TGBotProxy string `env:"TG_BOT_PROXY"`
	TGBotToken string `env:"TG_BOT_TOKEN"`
	SteamKey   string `env:"STEAM_KEY"`

	AllowedOrigins string `env:"ALLOWED_ORIGINS"`
	AllowedMethods string `env:"ALLOWED_METHODS"`

	InitUserName     string `env:"INIT_USER_NAME"`
	InitUserLogin    string `env:"INIT_USER_LOGIN"`
	InitUserPassword string `env:"INIT_USER_PASS"`
}

func SetupVariables() *Variables {
	var env Variables
	if err := envconfig.Process(context.Background(), &env); err != nil {
		slog.Error("Не удалось загрузить переменные окружения", "err", err)
		panic(err)
	}
	return &env
}
