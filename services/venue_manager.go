package bookingservices

import (
	bookingdatabase "booking-service/db"
	bookingconfig "booking-service/internal/config"
	bookingmodels "booking-service/models"
	bookingfilter "booking-service/models/filter"
	bookingutils "booking-service/utils"
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"log/slog"
	"time"
)

type VenueManager struct {
	db    *bookingdatabase.DB
	cfg   *bookingconfig.Config
	log   *slog.Logger
	utils *bookingutils.TokenUtils
}

func NewVenueManager(
	db *bookingdatabase.DB,
	cfg *bookingconfig.Config,
	log *slog.Logger,
	utils *bookingutils.TokenUtils,
) *VenueManager {
	return &VenueManager{
		db:    db,
		cfg:   cfg,
		log:   log,
		utils: utils,
	}
}

func (m *VenueManager) GetPublicVenueByGuid(guid uuid.UUID) (*bookingmodels.VenueDTO, error) {
	row := m.db.Pool.QueryRow(context.Background(), `
			SELECT 
			    * 
			FROM get_public_venues($2)
			WHERE guid = $1;
			`, guid, time.Now())

	var venue bookingmodels.VenueDTO

	err := row.Scan(
		&venue.GUID,
		&venue.NetworkGUID,
		&venue.NetworkName,
		&venue.OwnerUserGUID,
		&venue.Name,
		&venue.Tags,
		&venue.Description,
		&venue.Category,
		&venue.Address,
		&venue.ShortAddress,
		&venue.Seq,
		&venue.Latitude,
		&venue.Longitude,
		&venue.DeliveryRadiusKm,
		&venue.BookingHorizonDay,
		&venue.Rating,
		&venue.Verified,
		&venue.Status,
		&venue.OpenTime,
		&venue.CloseTime,
		&venue.CreatedAt,
		&venue.UpdatedAt,
		&venue.DeletedAt,
		&venue.Contacts,
		&venue.WorksDay,
		&venue.Images,
	)
	if err != nil {
		return nil, err
	}
	return &venue, nil
}
func (m *VenueManager) GetPublicVenuesList(filter *bookingfilter.VenueFilter) ([]bookingmodels.VenueDTO, uint, error) {
	args := make([]interface{}, 0)
	argPos := 1

	baseQuery := ""

	//Динамические фильтры
	if filter.SearchDate != nil {
		baseQuery += fmt.Sprintf(" FROM get_public_venues($%d) ", argPos)
		args = append(args, filter.SearchDate)
		argPos++
	} else {
		baseQuery = `
			FROM get_public_venues()
			--WHERE deleted_at IS NULL AND verified = true AND status = 'active'
    	`
	}

	//if filter.Status != "" {
	//	baseQuery += fmt.Sprintf(" AND status = $%d", argPos)
	//	args = append(args, filter.Status)
	//	argPos++
	//}

	// ---- 1. Запрос на COUNT ----
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total uint
	if err := m.db.Pool.QueryRow(context.Background(), countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// ---- 2. Запрос на данные ----
	dataQuery := `
        SELECT *
    ` + baseQuery

	if filter.Limit > 0 {
		dataQuery += fmt.Sprintf(" LIMIT $%d", argPos)
		args = append(args, filter.Limit)
		argPos++
	}
	if filter.Offset > 0 {
		dataQuery += fmt.Sprintf(" OFFSET $%d", argPos)
		args = append(args, filter.Offset)
		argPos++
	}

	rows, err := m.db.Pool.Query(context.Background(), dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var venues []bookingmodels.VenueDTO

	for rows.Next() {
		var contactsRaw json.RawMessage
		var worksDayRaw json.RawMessage

		var venue bookingmodels.VenueDTO
		err = rows.Scan(
			&venue.GUID,
			&venue.NetworkGUID,
			&venue.NetworkName,
			&venue.OwnerUserGUID,
			&venue.Name,
			&venue.Tags,
			&venue.Description,
			&venue.Category,
			&venue.Address,
			&venue.ShortAddress,
			&venue.Seq,
			&venue.Latitude,
			&venue.Longitude,
			&venue.DeliveryRadiusKm,
			&venue.BookingHorizonDay,
			&venue.Rating,
			&venue.Verified,
			&venue.Status,
			&venue.OpenTime,
			&venue.CloseTime,
			&venue.CreatedAt,
			&venue.UpdatedAt,
			&venue.DeletedAt,
			&contactsRaw,
			&worksDayRaw,
			&venue.Images,
		)
		if err != nil {
			continue
		}

		err = json.Unmarshal(contactsRaw, &venue.Contacts)
		if err != nil {
			continue
		}

		err = json.Unmarshal(worksDayRaw, &venue.WorksDay)
		if err != nil {
			continue
		}

		venues = append(venues, venue)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return venues, total, nil
}
func (m *VenueManager) GetPublicVenuesMapList(filter *bookingfilter.VenueFilter) ([]bookingmodels.VenueDTO, uint, error) {
	args := make([]interface{}, 0)
	argPos := 1

	baseQuery := ""

	//Динамические фильтры
	if filter.SearchDate != nil {
		baseQuery += fmt.Sprintf(" FROM get_public_venues($%d) ", argPos)
		args = append(args, filter.SearchDate)
		argPos++
	} else {
		baseQuery = `
			FROM get_public_venues()
			--WHERE deleted_at IS NULL AND verified = true AND status = 'active'
    	`
	}

	//if filter.Status != "" {
	//	baseQuery += fmt.Sprintf(" AND status = $%d", argPos)
	//	args = append(args, filter.Status)
	//	argPos++
	//}

	// ---- 1. Запрос на COUNT ----
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total uint
	if err := m.db.Pool.QueryRow(context.Background(), countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// ---- 2. Запрос на данные ----
	dataQuery := `
        SELECT *
    ` + baseQuery

	if filter.Limit > 0 {
		dataQuery += fmt.Sprintf(" LIMIT $%d", argPos)
		args = append(args, filter.Limit)
		argPos++
	}
	if filter.Offset > 0 {
		dataQuery += fmt.Sprintf(" OFFSET $%d", argPos)
		args = append(args, filter.Offset)
		argPos++
	}

	rows, err := m.db.Pool.Query(context.Background(), dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var venues []bookingmodels.VenueDTO

	for rows.Next() {

		var contactsRaw json.RawMessage
		var worksDayRaw json.RawMessage

		var venue bookingmodels.VenueDTO
		err = rows.Scan(
			&venue.GUID,
			&venue.NetworkGUID,
			&venue.NetworkName,
			&venue.OwnerUserGUID,
			&venue.Name,
			&venue.Tags,
			&venue.Description,
			&venue.Category,
			&venue.Address,
			&venue.ShortAddress,
			&venue.Seq,
			&venue.Latitude,
			&venue.Longitude,
			&venue.DeliveryRadiusKm,
			&venue.BookingHorizonDay,
			&venue.Rating,
			&venue.Verified,
			&venue.Status,
			&venue.OpenTime,
			&venue.CloseTime,
			&venue.CreatedAt,
			&venue.UpdatedAt,
			&venue.DeletedAt,
			&contactsRaw,
			&worksDayRaw,
			&venue.Images,
		)
		if err != nil {
			continue
		}

		err = json.Unmarshal(contactsRaw, &venue.Contacts)
		if err != nil {
			continue
		}

		err = json.Unmarshal(worksDayRaw, &venue.WorksDay)
		if err != nil {
			continue
		}

		venues = append(venues, venue)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return venues, total, nil
}
func (m *VenueManager) GetPublicAvailabilityTables(venueGUID uuid.UUID, requestDateTimePar *time.Time) ([]bookingmodels.Availability, error) {

	var requestDateTime time.Time
	if requestDateTimePar == nil {
		requestDateTime = time.Now()
	} else {
		requestDateTime = *requestDateTimePar
	}

	rows, err := m.db.Pool.Query(context.Background(), `
			SELECT
			    table_guid,
				free_start,
				free_end,
				min_guests,
				max_guests
			FROM get_available_tables($1, $2)`, venueGUID, requestDateTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var availabilities []bookingmodels.Availability

	for rows.Next() {
		var availability bookingmodels.Availability
		err = rows.Scan(
			&availability.TableGUID,
			&availability.StartTime,
			&availability.EndTime,
			&availability.MinGuests,
			&availability.MaxGuests,
		)
		if err != nil {
			continue
		}

		availabilities = append(availabilities, availability)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return availabilities, nil
}
func (m *VenueManager) GetPublicVenueHallMaps(venueGUID uuid.UUID) ([]bookingmodels.VenueZoneDTO, error) {
	query := `
        SELECT 
            vz.guid AS zone_guid,
            vz.venue_guid,
            vz.pos_x AS zone_pos_x,
            vz.pos_y AS zone_pos_y,
            vz.width AS zone_width,
            vz.height AS zone_height,
            vz.name AS zone_name,
            vz.type AS zone_type,
            
            t.guid AS table_guid,
            t.zone_guid AS table_zone_guid,
            t.name AS table_name,
            t.seats AS table_seats,
            t.pos_x AS table_pos_x,
            t.pos_y AS table_pos_y,
            t.width AS table_width,
            t.height AS table_height,
            t.min_guests AS table_min_guests,
            t.max_guests AS table_max_guests,
            t.rotation AS table_rotation,
            t.is_active AS table_is_active
        FROM 
            venue_zones vz
        LEFT JOIN 
            tables t ON t.zone_guid = vz.guid
        WHERE 
            vz.venue_guid = $1
        ORDER BY 
            vz.guid, t.guid;
    `

	rows, err := m.db.Pool.Query(context.Background(), query, venueGUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Карта для зон: ключ — GUID зоны, значение — указатель на VenueZoneDTO
	zoneMap := make(map[uuid.UUID]*bookingmodels.VenueZoneDTO)
	var zones []*bookingmodels.VenueZoneDTO // Используем слайс указателей

	for rows.Next() {
		var (
			zoneGUID   uuid.UUID
			venueGUID  uuid.UUID
			zonePosX   int
			zonePosY   int
			zoneWidth  int
			zoneHeight int
			zoneName   string
			zoneType   string

			tableGUID      uuid.UUID
			tableZoneGUID  uuid.UUID
			tableName      string
			tableSeats     int
			tablePosX      int
			tablePosY      int
			tableWidth     int
			tableHeight    int
			tableMinGuests int
			tableMaxGuests int
			tableRotation  float64
			tableIsActive  bool
		)

		err := rows.Scan(
			&zoneGUID, &venueGUID, &zonePosX, &zonePosY, &zoneWidth, &zoneHeight, &zoneName, &zoneType,
			&tableGUID, &tableZoneGUID, &tableName, &tableSeats, &tablePosX, &tablePosY,
			&tableWidth, &tableHeight, &tableMinGuests, &tableMaxGuests, &tableRotation, &tableIsActive,
		)
		if err != nil {
			return nil, err
		}

		// Получаем или создаем зону
		zone, exists := zoneMap[zoneGUID]
		if !exists {
			zone = &bookingmodels.VenueZoneDTO{
				GUID:      zoneGUID,
				VenueGUID: venueGUID,
				PosX:      zonePosX,
				PosY:      zonePosY,
				Width:     zoneWidth,
				Height:    zoneHeight,
				Name:      zoneName,
				Type:      zoneType,
				Tables:    []bookingmodels.TableDTO{},
			}
			zoneMap[zoneGUID] = zone
			zones = append(zones, zone) // Добавляем указатель в слайс
		}

		// Проверяем, есть ли таблица (LEFT JOIN может вернуть NULL)
		if tableGUID != uuid.Nil {
			table := bookingmodels.TableDTO{
				GUID:      tableGUID,
				ZoneGUID:  tableZoneGUID,
				Name:      tableName,
				Seats:     tableSeats,
				PosX:      tablePosX,
				PosY:      tablePosY,
				Width:     tableWidth,
				Height:    tableHeight,
				MinGuests: tableMinGuests,
				MaxGuests: tableMaxGuests,
				Rotation:  tableRotation,
				IsActive:  tableIsActive,
			}

			zone.Tables = append(zone.Tables, table)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Конвертируем слайс указателей в слайс значений
	result := make([]bookingmodels.VenueZoneDTO, len(zones))
	for i, zonePtr := range zones {
		result[i] = *zonePtr
	}

	return result, nil
}
func (m *VenueManager) GetPublicVenueMenu(venueGUID uuid.UUID, requestDateTime *time.Time) ([]bookingmodels.MenuCategoryDTO, error) {

	if requestDateTime == nil {
		timeNow := time.Now()
		requestDateTime = &timeNow
	}

	rows, err := m.db.Pool.Query(context.Background(), `
			SELECT
				category_guid,
				category_name,
				category_description,
				menu_items
			FROM get_available_menu_for_venue($1, $2)`, venueGUID, requestDateTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []bookingmodels.MenuCategoryDTO

	for rows.Next() {
		var raw json.RawMessage
		var category bookingmodels.MenuCategoryDTO
		err = rows.Scan(
			&category.GUID,
			&category.Name,
			&category.Description,
			&raw,
		)
		if err != nil {
			continue
		}

		err = json.Unmarshal(raw, &category.MenuItems)
		if err != nil {
			continue
		}

		categories = append(categories, category)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}
