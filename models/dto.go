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

// NextEventDTO соответствует таблице bookings. :contentReference[oaicite:1]{index=1}
type NextEventDTO struct {
	GUID            uuid.UUID  `json:"guid"`
	VenueGUID       uuid.UUID  `json:"venue_guid"`
	UserGUID        uuid.UUID  `json:"user_guid"`
	PerformedByGUID *uuid.UUID `json:"performed_by_guid"`

	StartTime         time.Time `json:"start_time"`
	VenueName         string    `json:"venue_name"`
	VenueShortAddress string    `json:"venue_short_address"`
	GuestName         string    `json:"guest_name"`
	GuestCount        int       `json:"guest_count"`
	Status            string    `json:"status"`
	PerformedByName   *string   `json:"performed_by_name"`

	PaymentGUID   *uuid.UUID `json:"payment_guid"`
	Amount        *float64   `json:"amount"`
	PaymentStatus *string    `json:"payment_status"`
	PaidAt        *time.Time `json:"paid_at"`
}

// BookingDTO соответствует таблице bookings. :contentReference[oaicite:1]{index=1}
type BookingDTO struct {
	VenueGUID       uuid.UUID  `json:"venue_guid"`
	UserGUID        uuid.UUID  `json:"user_guid"`
	PromoGUID       *uuid.UUID `json:"promo_guid"`
	PerformedByGUID *uuid.UUID `json:"performed_by_guid"`
	PerformedByName *string    `json:"performed_by_name"`

	StartTime         time.Time  `json:"start_time"`
	ExpectedEndTime   time.Time  `json:"expected_end_time"`
	ActualEndTime     *time.Time `json:"actual_end_time"`
	VenueName         string     `json:"venue_name"`          // Добавить
	VenueShortAddress string     `json:"venue_short_address"` // Добавить
	Status            string     `json:"status"`
	Phone             string     `json:"phone"`
	GuestName         string     `json:"guest_name"`
	GuestCount        int        `json:"guest_count"`
	SpecialRequest    string     `json:"special_request"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	GUID      uuid.UUID  `json:"guid"`

	PaymentGUID   *uuid.UUID `json:"payment_guid"`
	Amount        *float64   `json:"amount"`
	PaymentStatus *string    `json:"payment_status"`
	PaidAt        *time.Time `json:"paid_at"`

	MenuItems []BookingMenuItemDTO `json:"menu_items"`
	Tables    []BookingTableDTO    `json:"tables"`
}

// BookingMenuItemDTO соответствует таблице booking_menu_items. :contentReference[oaicite:1]{index=1}
type BookingMenuItemDTO struct {
	BookingGUID  uuid.UUID `json:"booking_guid"`
	MenuItemGUID uuid.UUID `json:"menu_item_guid"`
	Type         string    `json:"type"`
	Title        string    `json:"title"`
	Price        float64   `json:"price"`
	Quantity     int       `json:"quantity"`
}

// BookingTableDTO соответствует таблице booking_tables. :contentReference[oaicite:1]{index=1}
type BookingTableDTO struct {
	BookingGUID uuid.UUID `json:"booking_guid"`
	Title       string    `json:"title"`
	TableGUID   uuid.UUID `json:"table_guid"`
}

// MenuCategoryDTO соответствует таблице menu_categories. :contentReference[oaicite:1]{index=1}
type MenuCategoryDTO struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	GUID        uuid.UUID `json:"guid"`

	MenuItems []MenuItemDTO `json:"menu_items"`
}

// MenuItemDTO соответствует таблице menu_items. :contentReference[oaicite:2]{index=2}
type MenuItemDTO struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	ImageUrl    string   `json:"image_url"`
	Allergens   []string `json:"allergens"`
	Calories    int      `json:"calories"`
	Discount    int      `json:"discount"`

	GUID uuid.UUID `json:"guid"`
}

// VenueNetworkDTO соответствует таблице venue_networks. :contentReference[oaicite:1]{index=1}
type VenueNetworkDTO struct {
	OwnerUserGUID uuid.UUID `json:"owner_user_guid"`

	Name        string `json:"name"`
	Description string `json:"description"`
	Verified    bool   `json:"verified"`
	LogoUrl     string `json:"logo_url"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	GUID      uuid.UUID  `json:"guid"`

	Venues []VenueDTO `json:"venues"`
}

// VenueDTO соответствует таблице venues. :contentReference[oaicite:1]{index=1}
type VenueDTO struct {
	NetworkGUID       uuid.UUID `json:"network_guid"`
	NetworkName       string    `json:"network_name"`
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

	OpenTime  time.Time `json:"open_time"`
	CloseTime time.Time `json:"close_time"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	GUID      uuid.UUID  `json:"guid"`

	Contacts []VenueContactDTO  `json:"contacts"`
	WorksDay []VenueScheduleDTO `json:"works_day"`
	Images   []string           `json:"images"`
}

// VenueContactDTO соответствует таблице venue_contacts. :contentReference[oaicite:2]{index=2}
type VenueContactDTO struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// VenueScheduleDTO соответствует таблице venue_schedule. :contentReference[oaicite:4]{index=4}
type VenueScheduleDTO struct {
	Date   time.Time `json:"date"`
	Reason *string   `json:"reason,omitempty"`

	DayOfWeek time.Weekday `json:"day_of_week"`
	OpenTime  string       `json:"open_time"`
	CloseTime string       `json:"close_time"`
}

// Helper methods to parse as time
func (d *VenueScheduleDTO) GetOpenTime() (time.Time, error) {
	return time.Parse("15:04", d.OpenTime)
}

func (d *VenueScheduleDTO) GetCloseTime() (time.Time, error) {
	return time.Parse("15:04", d.CloseTime)
}

// VenueZoneDTO соответствует таблице venue_zones. :contentReference[oaicite:6]{index=6}
type VenueZoneDTO struct {
	GUID uuid.UUID `json:"guid"`

	VenueGUID uuid.UUID `json:"venue_guid"`
	PosX      int       `json:"pos_x"`
	PosY      int       `json:"pos_y"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`

	Tables []TableDTO `json:"tables"`
}

// TableDTO соответствует таблице tables. :contentReference[oaicite:7]{index=7}
type TableDTO struct {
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
