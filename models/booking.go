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

// Booking соответствует таблице bookings. :contentReference[oaicite:1]{index=1}
type Booking struct {
	VenueGUID       uuid.UUID  `json:"venue_guid"`
	UserGUID        uuid.UUID  `json:"user_guid"`
	PromoGUID       uuid.UUID  `json:"promo_guid"`
	PerformedByGUID *uuid.UUID `json:"performed_by_guid"`
	PerformedByName *string    `json:"performed_by_name"`

	StartTime       time.Time  `json:"start_time"`
	ExpectedEndTime time.Time  `json:"expected_end_time"`
	ActualEndTime   *time.Time `json:"actual_end_time"`
	Status          string     `json:"status"`
	Phone           string     `json:"Phone"`
	GuestName       string     `json:"guest_name"`
	GuestCount      int        `json:"guest_count"`
	SpecialRequest  string     `json:"special_request"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	GUID      uuid.UUID  `json:"guid"`

	PaymentGUID   *uuid.UUID `json:"payment_guid"`
	Amount        *float64   `json:"amount"`
	PaymentStatus *string    `json:"payment_status"`
	PaidAt        *time.Time `json:"paid_at"`
}

// BookingMenuItem соответствует таблице booking_menu_items. :contentReference[oaicite:1]{index=1}
type BookingMenuItem struct {
	BookingGUID  uuid.UUID `json:"booking_guid"`
	MenuItemGUID uuid.UUID `json:"menu_item_guid"`
	Type         string    `json:"type"`
	Title        string    `json:"title"`
	Price        float64   `json:"price"`
	Quantity     int       `json:"quantity"`
}

// BookingTable соответствует таблице booking_tables. :contentReference[oaicite:1]{index=1}
type BookingTable struct {
	BookingGUID uuid.UUID `json:"booking_guid"`
	Title       string    `json:"title"`
	TableGUID   uuid.UUID `json:"table_guid"`
}

// BookingTransfer соответствует таблице booking_transfers. :contentReference[oaicite:2]{index=2}
type BookingTransfer struct {
	GUID            uuid.UUID  `json:"guid"`
	BookingGUID     uuid.UUID  `json:"booking_guid"`
	FromTableGUID   uuid.UUID  `json:"from_table_guid"`
	FromTableTitle  uuid.UUID  `json:"from_table_title"`
	ToTableGUID     uuid.UUID  `json:"to_table_guid"`
	ToTableTitle    uuid.UUID  `json:"to_table_title"`
	TransferTime    *time.Time `json:"transfer_time"`
	PerformedByGUID *uuid.UUID `json:"performed_by_guid"`
	PerformedByName string     `json:"performed_by_name"`
	Status          string     `json:"status"`
}

// DepositPolicy соответствует таблице deposit_policies. :contentReference[oaicite:3]{index=3}
type DepositPolicy struct {
	GUID       uuid.UUID       `json:"guid"`
	VenueGUID  uuid.UUID       `json:"venue_guid"`
	Amount     float64         `json:"amount"`
	Type       string          `json:"type"`
	ActiveType string          `json:"active_type"`
	ActiveFrom *time.Time      `json:"active_from"`
	ActiveTo   *time.Time      `json:"active_to"`
	DaysOfWeek *[]time.Weekday `json:"days_of_week"`
	StartTime  *time.Time      `json:"start_time"`
	EndTime    *time.Time      `json:"end_time"`
}

// Payment соответствует таблице payments. :contentReference[oaicite:4]{index=4}
type Payment struct {
	GUID          uuid.UUID  `json:"guid"`
	UserGUID      uuid.UUID  `json:"user_guid"`
	BookingGUID   uuid.UUID  `json:"booking_guid"`
	Amount        float64    `json:"amount"`
	Status        string     `json:"status"`
	PaymentMethod string     `json:"payment_method"`
	CreatedAt     time.Time  `json:"created_at"`
	PaidAt        *time.Time `json:"paid_at"`
}

// Occupancy соответствует таблице table_occupancy. :contentReference[oaicite:5]{index=5}
type Occupancy struct {
	VenueGUID uuid.UUID `json:"venue_guid"`
	TableGUID uuid.UUID `json:"table_guid"`

	GuestCount int       `json:"guest_count"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	Status     string    `json:"status"`
	UpdatedAt  time.Time `json:"updated_at"`
}

//
// Агрегаты
//

// Availability соответствует таблице table_availability. :contentReference[oaicite:6]{index=6}
type Availability struct {
	VenueGUID uuid.UUID `json:"venue_guid"`
	TableGUID uuid.UUID `json:"table_guid"`
	MinGuests int       `json:"min_guests"`
	MaxGuests int       `json:"max_guests"`

	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ActivityLog соответствует таблице activity_logs. :contentReference[oaicite:7]{index=7}
type ActivityLog struct {
	GUID      uuid.UUID `json:"guid"`
	UserGUID  uuid.UUID `json:"user_guid"`
	VenueGUID uuid.UUID `json:"venue_guid"`

	Action  string       `json:"action"`
	Details *interface{} `json:"details"`

	CreatedAt time.Time `json:"created_at"`
}
