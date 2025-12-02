package bookingmodels

import (
	"database/sql"
	"github.com/google/uuid"
	"time"
)

type Entity struct {
	ID        uint          `json:"id"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
	DeletedAt *sql.NullTime `json:"deleted_at"`
	Guid      uuid.UUID     `json:"guid"`
}

type PaginationResponse[T any] struct {
	Data       []T            `json:"data"`
	Pagination PaginationData `json:"pagination"`
}
type ApiResponse[T any, D any] struct {
	Data        *T     `json:"data"`
	Status      string `json:"status"`
	Description string `json:"description"`
	Error       *D     `json:"error"`
}

type PaginationData struct {
	Page   uint `json:"page"`
	Limit  uint `json:"limit"`
	Offset uint `json:"offset"`
	Total  uint `json:"total"`
	Pages  uint `json:"pages"`
}
