package bootstrap

import (
	"context"
	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
	"log/slog"
	"os"
	"secret-santa/internal/pkg/types"
)

type Application struct {
	Environment *Variables
	Database    *gorm.DB
	Logger      *slog.Logger
	Bot         *gotgbot.Bot
	Updater     *ext.Updater
	Config      types.StaticParams
	Cancel      context.CancelFunc
}

func App(initAdmin, initData bool) *Application {
	if err := godotenv.Load(".env"); err != nil {
		slog.Warn("No .env found")
	}
	if err := godotenv.Load(".env.local"); err != nil {
		slog.Warn("No .env found")
	}
	slog.Info("February")
	env := SetupVariables()
	logger := SetupLogger(env.LogName, env.IsProduction)
	db := ConnectToDatabase(env)
	if initAdmin {
		initAdminUser(db, env.InitUserName, env.InitUserLogin, env.InitUserPassword)
	}
	if initData {
		initBasicData(db)
	}
	err := os.MkdirAll(env.FileUploadPath, 0755)
	if err != nil {
		slog.Warn("Не удалось создать папку загрузки файлов", "FileUploadPath", env.FileUploadPath)
		os.Exit(1)
	}
	var bot *gotgbot.Bot
	var updater *ext.Updater
	if env.TGBotUse {
		bot, updater = SetupBot(env.TGBotProxy, env.TGBotToken)
	}
	return &Application{
		Environment: env,
		Database:    db,
		Logger:      logger,
		Bot:         bot,
		Updater:     updater,
		Config: types.StaticParams{
			TGBotToken:           env.TGBotToken,
			SteamApiToken:        env.SteamKey,
			GiftReportImagesPath: env.FileUploadPath,
		},
		Cancel: nil,
	}
}
