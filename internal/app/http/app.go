package bookinghttpapp

import (
	bookingcontrollers "booking-service/controllers"
	bookingconfig "booking-service/internal/config"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"net/http"
	"time"
)

type App struct {
	Server *http.Server
}

func NewApp(
	cfg *bookingconfig.Config,
	bookingController *bookingcontrollers.BookingController,
	notificationController *bookingcontrollers.NotificationController,
	promoController *bookingcontrollers.PromoController,
	venueController *bookingcontrollers.VenueController,
) *App {

	r := mux.NewRouter()
	rp := r.PathPrefix("/api/restorator").Subrouter()
	// Настройка CORS
	headersOk := handlers.AllowedHeaders([]string{"Content-Type", "Authorization"})
	originsOk := handlers.AllowedOrigins([]string{"http://localhost:3000", "https://service.uniquiq.ru", "https://backend.uniquiq.ru", "https://auth.uniquiq.ru", "https://service2.uniquiq.ru"}) // Разрешить все домены (не для продакшена!)
	methodsOk := handlers.AllowedMethods([]string{"GET", "HEAD", "POST", "PUT", "DELETE", "OPTIONS"})
	credOk := handlers.AllowCredentials()
	ageOk := handlers.MaxAge(86400)

	bookingController.RegisterController(rp)
	notificationController.RegisterController(rp)
	promoController.RegisterController(rp)
	venueController.RegisterController(rp)

	srv := &http.Server{
		Handler:      handlers.CORS(originsOk, headersOk, methodsOk, credOk, ageOk)(r),
		Addr:         cfg.HttpAddress + ":" + cfg.HttpPort,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	return &App{
		Server: srv,
	}
}
