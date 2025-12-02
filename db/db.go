package bookingdatabase

import (
	bookingconfig "booking-service/internal/config"
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
)

type DB struct {
	log  *slog.Logger
	Pool *pgxpool.Pool
}

func NewDB(log *slog.Logger, cfg *bookingconfig.Config) *DB {
	pool, err := pgxpool.New(context.Background(), cfg.DBConnectionString)
	if err != nil {
		log.Error("Unable to connect to database", "error", err)
	}

	return &DB{
		log:  log,
		Pool: pool,
	}
}
