package bookingapplication

import (
	bookinghttpapp "booking-service/internal/app/http"
	bookingconfig "booking-service/internal/config"
	"log/slog"
)

type App struct {
	log       *slog.Logger
	cfg       *bookingconfig.Config
	ServerApp *bookinghttpapp.App
}

func NewApp(log *slog.Logger, cfg *bookingconfig.Config, server *bookinghttpapp.App) *App {
	return &App{
		log:       log,
		cfg:       cfg,
		ServerApp: server,
	}
}
