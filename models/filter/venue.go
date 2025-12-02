package bookingfilter

import (
	"github.com/google/uuid"
	"time"
)

type VenueFilter struct {
	Limit       uint       `json:"limit"`
	Offset      uint       `json:"offset"`
	NetworkGUID uuid.UUID  `json:"network_guid"`
	SearchDate  *time.Time `json:"search_date"`
}
