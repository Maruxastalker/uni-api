package main

import (
	bookingcontrollers "booking-service/controllers"
	bookingdatabase "booking-service/db"
	bookingapplication "booking-service/internal/app"
	bookinghttpapp "booking-service/internal/app/http"
	bookinghttpmiddleware "booking-service/internal/app/http/middleware"
	bookingconfig "booking-service/internal/config"
	"booking-service/internal/lib/logger/handlers/slogpretty"
	bookingservices "booking-service/services"
	bookingutils "booking-service/utils"
	"context"
	"go.uber.org/dig"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

var container *dig.Container

var MoscowLocation *time.Location

func init() {
	var err error
	MoscowLocation, err = time.LoadLocation("Europe/Moscow")
	if err != nil {
		panic(err) // Обработайте ошибку
	}
	// Опционально: Установите TZ, если нужно изменить time.Local глобально
	// Но лучше не полагаться на time.Local, используйте explicit зоны
}

func main() {
	container = dig.New()

	_ = container.Provide(bookingconfig.MustLoad)
	_ = container.Provide(setupLogger)
	_ = container.Provide(bookingdatabase.NewDB)
	_ = container.Provide(bookinghttpmiddleware.NewHTTPAuthMiddleware)
	_ = container.Provide(bookingservices.NewVenueManager)
	_ = container.Provide(bookingservices.NewBookingManager)
	_ = container.Provide(bookingservices.NewNotificationManager)
	_ = container.Provide(bookingservices.NewPromoManager)
	_ = container.Provide(bookinghttpapp.NewApp)
	_ = container.Provide(bookingcontrollers.NewBookingController)
	_ = container.Provide(bookingcontrollers.NewNotificationController)
	_ = container.Provide(bookingcontrollers.NewPromoController)
	_ = container.Provide(bookingcontrollers.NewVenueController)
	_ = container.Provide(bookingapplication.NewApp)
	_ = container.Provide(bookingutils.NewTokenUtils)

	if err := container.Invoke(func(log *slog.Logger, app *bookingapplication.App) {

		go func() {
			log.Info("Starting Restorator Service")
			if err := app.ServerApp.Server.ListenAndServe(); err != nil {
				log.Info(err.Error())
			}
		}()

		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

		<-stop

		if err := app.ServerApp.Server.Shutdown(context.Background()); err != nil {
			log.Error(err.Error())
		}

	}); err != nil {
		_ = container.Invoke(func(log *slog.Logger) {
			log.Error("failed to start Restorator", err)
		})
	}
}

func setupLogger(cfg *bookingconfig.Config) *slog.Logger {

	var log *slog.Logger

	switch cfg.Env {
	case envLocal:
		log = setupPrettySlog()
	case envDev:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProd:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}

func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)
}
