package app

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/winterkl/shift-compliance-engine/config"
	"github.com/winterkl/shift-compliance-engine/internal/app/di"
	"github.com/winterkl/shift-compliance-engine/pkg/closer"
)

type App struct {
	di *di.Container
}

func NewApp(cfg *config.Config) *App {
	return &App{
		di: di.New(cfg),
	}
}

func (app *App) Run() {

	app.di.InitListeners()
	app.di.InitRouter()

	go func() {
		// http.ErrServerClosed возвращается при штатной остановке, это не ошибка
		if err := app.di.HTTPServer().Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTPServer.Start: %v", err)
		}
	}()

	app.gracefulShutdown()
}

// gracefulShutdown - мягкая остановка сервиса
func (app *App) gracefulShutdown() {

	const (
		shutdownTimeout = 10 * time.Second
	)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	closeManager := closer.New()
	closeManager.Add(app.di.DB())

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	closeManager.AddFunc(func() error {
		return app.di.HTTPServer().Shutdown(ctx)
	})

	// Закрытие активных соединений
	if err := closeManager.Close(); err != nil {
		log.Printf("closeManager.Close: %v", err)
	}
}
