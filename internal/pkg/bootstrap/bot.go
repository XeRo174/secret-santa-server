package bootstrap

import (
	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

func SetupBot(proxy, token string) (*gotgbot.Bot, *ext.Updater) {
	proxyURL, err := url.Parse(proxy)
	if err != nil {
		slog.Error("Ошибка парсинга прокси", "err", err)
		panic(err)
	}

	httpClient := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		},
	}

	bot, err := gotgbot.NewBot(token, &gotgbot.BotOpts{
		RequestOpts: &gotgbot.RequestOpts{
			Timeout: 30 * time.Second,
		},
		BotClient: &gotgbot.BaseBotClient{
			Client:             *httpClient,
			UseTestEnvironment: false,
			DefaultRequestOpts: nil,
		},
	})
	if err != nil {
		slog.Error("Ошибка создания телеграм бота", "err", err)
		panic(err)
	}
	dispatcher := ext.NewDispatcher(&ext.DispatcherOpts{
		Processor: nil,
		Error: func(b *gotgbot.Bot, ctx *ext.Context, err error) ext.DispatcherAction {
			slog.Error("Ошибка в обработчике бота", "err", err)
			return ext.DispatcherActionNoop
		},
		Panic:            nil,
		UnhandledErrFunc: nil,
		Logger:           nil,
		MaxRoutines:      0,
	})
	updater := ext.NewUpdater(dispatcher, nil)
	return bot, updater

}
