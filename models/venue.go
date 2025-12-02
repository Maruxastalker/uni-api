package bookingmodels

import (
	"github.com/google/uuid"
	"time"
)

//
// Вспомогательные константы/типы
//

//
// Таблицы-справочники и сущности
//

// Roles соответствует таблице roles. :contentReference[oaicite:1]{index=1}
type Roles struct {
	UserGUID  uuid.UUID `json:"user_guid"`
	VenueGUID uuid.UUID `json:"venue_guid"`

	Type string `json:"type"`

	GUID uuid.UUID `json:"guid"`
}

// VenueNetwork соответствует таблице venue_networks. :contentReference[oaicite:1]{index=1}
type VenueNetwork struct {
	OwnerUserGUID uuid.UUID `json:"owner_user_guid"`

	Name        string `json:"name"`
	Description string `json:"description"`
	Verified    bool   `json:"verified"`
	LogoUrl     string `json:"logo_url"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	GUID      uuid.UUID  `json:"guid"`
}

// Venue соответствует таблице venues. :contentReference[oaicite:1]{index=1}
type Venue struct {
	NetworkGUID       uuid.UUID `json:"network_guid"`
	OwnerUserGUID     uuid.UUID `json:"owner_user_guid"`
	Name              string    `json:"name"`
	Tags              []string  `json:"tags"`
	Description       string    `json:"description"`
	Category          string    `json:"category"`
	Address           string    `json:"address"`
	ShortAddress      string    `json:"short_address"`
	Seq               int       `json:"seq"`
	Latitude          *float64  `json:"latitude"`
	Longitude         *float64  `json:"longitude"`
	DeliveryRadiusKm  float64   `json:"delivery_radius_km"`
	BookingHorizonDay int       `json:"booking_horizon_day"`
	Rating            float64   `json:"rating"`
	Verified          bool      `json:"verified"`
	Status            string    `json:"status"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	GUID      uuid.UUID  `json:"guid"`
}

// VenueContact соответствует таблице venue_contacts. :contentReference[oaicite:2]{index=2}
type VenueContact struct {
	VenueGUID uuid.UUID `json:"venue_guid"`

	Type  string `json:"type"`
	Value string `json:"value"`

	GUID uuid.UUID `json:"guid"`
}

// VenueMedia соответствует таблице venue_media. :contentReference[oaicite:3]{index=3}
type VenueMedia struct {
	VenueGUID uuid.UUID `json:"venue_guid"`

	MediaType string `json:"media_type"`
	Url       string `json:"url"`

	GUID uuid.UUID `json:"guid"`
}

// VenueSchedule соответствует таблице venue_schedule. :contentReference[oaicite:4]{index=4}
type VenueSchedule struct {
	VenueGUID uuid.UUID `json:"venue_guid"`

	DayOfWeek time.Weekday `json:"day_of_week"`
	OpenTime  time.Time    `json:"open_time"`
	CloseTime time.Time    `json:"close_time"`

	GUID uuid.UUID `json:"guid"`
}

// VenueScheduleException соответствует таблице venue_schedule_exceptions. :contentReference[oaicite:5]{index=5}
type VenueScheduleException struct {
	VenueGUID uuid.UUID `json:"venue_guid"`

	Date      time.Time      `json:"date"`
	OpenTime  *time.Duration `json:"open_time"`
	CloseTime *time.Duration `json:"close_time"`
	Reason    string         `json:"reason,omitempty"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	GUID      uuid.UUID  `json:"guid"`
}

// VenueZone соответствует таблице venue_zones. :contentReference[oaicite:6]{index=6}
type VenueZone struct {
	GUID uuid.UUID `json:"guid"`

	VenueGUID uuid.UUID `json:"venue_guid"`
	PosX      int       `json:"pos_x"`
	PosY      int       `json:"pos_y"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
}

// Table соответствует таблице tables. :contentReference[oaicite:7]{index=7}
type Table struct {
	GUID     uuid.UUID `json:"guid"`
	ZoneGUID uuid.UUID `json:"zone_guid"`

	Name      string  `json:"name"`
	Seats     int     `json:"seats"`
	PosX      int     `json:"pos_x"`
	PosY      int     `json:"pos_y"`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	MinGuests int     `json:"min_guests"`
	MaxGuests int     `json:"max_guests"`
	Rotation  float64 `json:"rotation"`
	IsActive  bool    `json:"is_active"`
}

// Promotion соответствует таблице promotions. :contentReference[oaicite:7]{index=7}
type Promotion struct {
	VenueGUID uuid.UUID `json:"venue_guid"`
	UserGUID  uuid.UUID `json:"user_guid"`

	Title       string    `json:"title"`
	FirstTitle  string    `json:"first_title"`
	TwoTitle    string    `json:"two_title"`
	ThreeTitle  string    `json:"three_title"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	ImageUrl    string    `json:"image_url"`
	Status      string    `json:"status"`
	Seq         int       `json:"seq"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	GUID      uuid.UUID  `json:"guid"`
}

// Notification соответствует таблице notifications. :contentReference[oaicite:7]{index=7}
type Notification struct {
	UserGUID uuid.UUID `json:"user_guid"`

	Title       string `json:"title"`
	Type        string `json:"type"`
	Description string `json:"description"`
	IsChecked   bool   `json:"is_checked"`

	CreatedAt time.Time `json:"created_at"`
	GUID      uuid.UUID `json:"guid"`
}
