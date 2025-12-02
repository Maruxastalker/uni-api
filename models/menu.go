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

// MenuCategory соответствует таблице menu_categories. :contentReference[oaicite:1]{index=1}
type MenuCategory struct {
	VenueGuid   uuid.UUID `json:"venue_guid"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	GUID        uuid.UUID `json:"guid"`
	IsActive    bool      `json:"is_active"`
}

// MenuItem соответствует таблице menu_items. :contentReference[oaicite:2]{index=2}
type MenuItem struct {
	VenueGuid uuid.UUID `json:"venue_guid"`

	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	ImageUrl    string   `json:"image_url"`
	IsAvailable bool     `json:"is_available"`
	IsActive    bool     `json:"is_active"`
	Allergens   []string `json:"allergens"`
	Calories    int      `json:"calories"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	GUID      uuid.UUID  `json:"guid"`
}

// CategoryMenuItem соответствует таблице category_menu_items. :contentReference[oaicite:2]{index=2}
type CategoryMenuItem struct {
	CategoryGuid uuid.UUID `json:"category_guid"`
	MenuItemGuid uuid.UUID `json:"menu_item_guid"`
}

// MenuAvailabilityRule соответствует таблице menu_availability_rules. :contentReference[oaicite:2]{index=2}
type MenuAvailabilityRule struct {
	VenueGuid uuid.UUID `json:"venue_guid"`

	Name         string         `json:"name"`
	IsAvailable  bool           `json:"is_available"`
	IsSystemRule bool           `json:"is_system_rule"`
	IsHoliday    bool           `json:"is_holiday"`
	DayOfWeeks   []time.Weekday `json:"day_of_weeks"`

	StartTime *time.Duration `json:"start_time"`
	EndTime   *time.Duration `json:"end_time"`
	StartDate *time.Time     `json:"start_date"`
	EndDate   *time.Time     `json:"end_date"`
	GUID      uuid.UUID      `json:"guid"`
}

// MenuEntityRuleLink соответствует таблице menu_entity_rule_links. :contentReference[oaicite:2]{index=2}
type MenuEntityRuleLink struct {
	EntityGuid uuid.UUID `json:"entity_guid"`
	RuleGuid   uuid.UUID `json:"rule_guid"`

	EntityType           string `json:"entity_type"`
	IsSystemRelationship bool   `json:"is_system_relationship"`
	Priority             int    `json:"priority"`

	GUID uuid.UUID `json:"guid"`
}
