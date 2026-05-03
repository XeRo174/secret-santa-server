package main

import (
	"context"
	"errors"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"secret-santa/internal/pkg/api/route"
	"secret-santa/internal/pkg/bootstrap"
	"secret-santa/internal/pkg/bot"
	"syscall"
	"time"
)

// @Title Сервер управления Тайный Санта ДТФ
func main() {

	initAdminPtr := flag.Bool("init-admin", false, "a bool")
	initDataPtr := flag.Bool("init-data", false, "a bool")
	flag.Parse()

	app := bootstrap.App(*initAdminPtr, *initDataPtr)
	timeout := time.Duration(app.Environment.ContextTimeout) * time.Second

	ginInstance := bootstrap.SetupGin(app.Environment)
	route.SetupRoute(ginInstance, app, timeout)
	if app.Environment.TGBotUse {
		bot.SetupHandlers(app.Updater.Dispatcher, app, timeout)
		if err := app.Updater.StartPolling(app.Bot, nil); err != nil {
			app.Logger.Error("Ошибка запуска бота", "err", err)
			panic(err)
		}
	}
	srv := http.Server{
		Addr:    app.Environment.ServerAddress,
		Handler: ginInstance,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			app.Logger.Error("Сервер прекратил работу", "err", err)
		}
	}()
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	app.Logger.Info("Получен сигнал завершения, начинаем graceful shutdown")
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if app.Environment.TGBotUse {
		app.Updater.Stop()
	}
	if err := srv.Shutdown(ctx); err != nil {
		app.Logger.Error("Ошибка завершения http сервера", "err", err)
	}
	if db, err := app.Database.DB(); err == nil {
		db.Close()
	}
	app.Logger.Info("Сервер завершил работу")

}
