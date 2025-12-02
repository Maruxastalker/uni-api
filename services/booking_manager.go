package bookingservices

import (
	bookingdatabase "booking-service/db"
	bookingconfig "booking-service/internal/config"
	bookingmodels "booking-service/models"
	bookingfilter "booking-service/models/filter"
	bookingutils "booking-service/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"log/slog"
)

type BookingManager struct {
	db    *bookingdatabase.DB
	cfg   *bookingconfig.Config
	log   *slog.Logger
	utils *bookingutils.TokenUtils
}

func NewBookingManager(
	db *bookingdatabase.DB,
	cfg *bookingconfig.Config,
	log *slog.Logger,
	utils *bookingutils.TokenUtils,
) *BookingManager {
	return &BookingManager{
		db:    db,
		cfg:   cfg,
		log:   log,
		utils: utils,
	}
}

func (m *BookingManager) RequestCancelBooking(userGUID uuid.UUID, BookingGUID uuid.UUID) error {
	tx, err := m.db.Pool.BeginTx(context.Background(), pgx.TxOptions{})
	defer func() {
		if err != nil {
			err := tx.Rollback(context.Background())
			if err != nil {
				return
			}
		} else {
			err := tx.Commit(context.Background())
			if err != nil {
				return
			}
		}
	}()

	_, err = tx.Exec(context.Background(), `
			UPDATE bookings
			SET 
				status = $1
			WHERE guid = $2 AND user_guid = $3`, "cancelled_user", BookingGUID, userGUID)
	if err != nil {
		return err
	}

	var venueGUID uuid.UUID
	err = tx.QueryRow(context.Background(), `
			SELECT 
				venue_guid
			FROM bookings
			WHERE guid = $1`,
		BookingGUID,
	).Scan(&venueGUID)
	if err != nil {
		return fmt.Errorf("error select venue_guid: %v", err)
	}

	_, err = tx.Exec(context.Background(), `SELECT refresh_table_occupancy_for_venue($1)`, venueGUID)
	if err != nil {
		return fmt.Errorf("error refresh_table_occupancy_for_venue: %v", err)
	}

	return nil
}
func (m *BookingManager) RequestTransferBookingFromUser(userGUID uuid.UUID, bookingTransfer *bookingmodels.BookingTransfer) error {
	tx, err := m.db.Pool.BeginTx(context.Background(), pgx.TxOptions{})
	defer func() {
		if err != nil {
			err := tx.Rollback(context.Background())
			if err != nil {
				return
			}
		} else {
			err := tx.Commit(context.Background())
			if err != nil {
				return
			}
		}
	}()
	var bookingUserGUID uuid.UUID
	err = tx.QueryRow(context.Background(), `
			SELECT 
				user_guid
			FROM bookings
			WHERE guid = $1`,
		bookingTransfer.GUID,
	).Scan(&bookingUserGUID)
	if err != nil {
		return fmt.Errorf("error select user_guid: %v", err)
	}

	if userGUID == bookingUserGUID {
		return errors.New("user has not permission transfer table booking")
	}

	err = tx.QueryRow(context.Background(), `
		INSERT INTO booking_transfers (  
			guid,
			booking_guid,
			from_table_guid,
			from_table_title,
			to_table_guid,
			to_table_title,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING guid`,
		bookingTransfer.GUID,
		bookingTransfer.BookingGUID,
		bookingTransfer.FromTableGUID,
		bookingTransfer.FromTableTitle,
		bookingTransfer.ToTableGUID,
		bookingTransfer.ToTableTitle,
		"pending",
	).Scan(&bookingTransfer.GUID)
	if err != nil {
		return fmt.Errorf("error inserting request transfer: %v", err)
	}

	return nil
}
func (m *BookingManager) BookingFromUser(bookingDTO *bookingmodels.BookingDTO) error {
	tx, err := m.db.Pool.BeginTx(context.Background(), pgx.TxOptions{})
	defer func() {
		if err != nil {
			err := tx.Rollback(context.Background())
			if err != nil {
				return
			}
		} else {
			err := tx.Commit(context.Background())
			if err != nil {
				return
			}
		}
	}()

	err = tx.QueryRow(context.Background(), `
		INSERT INTO bookings (  
			guid,
			venue_guid,
			promo_guid,
			user_guid,
			start_time,
			expected_end_time,
			actual_end_time,
			status, -- pending, confirmed, checked_in, finished, cancelled, no_show
			venue_name, 
			venue_short_address, 
			phone, --
			guest_name, --
			guest_count,
			special_request,
			amount,
			paid_at,
			payment_guid,
			payment_status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
		RETURNING guid`,
		bookingDTO.GUID,
		bookingDTO.VenueGUID,
		bookingDTO.PromoGUID,
		bookingDTO.UserGUID,
		bookingDTO.StartTime,
		bookingDTO.ExpectedEndTime,
		bookingDTO.ActualEndTime,
		"pending",
		bookingDTO.VenueName,
		bookingDTO.VenueShortAddress,
		bookingDTO.Phone,
		bookingDTO.GuestName,
		bookingDTO.GuestCount,
		bookingDTO.SpecialRequest,
		bookingDTO.Amount,
		bookingDTO.PaidAt,
		bookingDTO.PaymentGUID,
		bookingDTO.PaymentStatus,
	).Scan(&bookingDTO.GUID)
	if err != nil {
		return fmt.Errorf("error inserting booking: %v", err)
	}

	for _, item := range bookingDTO.Tables {
		_, err = tx.Exec(context.Background(), `
		INSERT INTO booking_tables (  
			booking_guid,
			title,
			table_guid
		)
		VALUES ($1, $2, $3)`,
			item.BookingGUID,
			item.Title,
			item.TableGUID,
		)
		if err != nil {
			return fmt.Errorf("error inserting booking table: %v", err)
		}
	}

	for _, item := range bookingDTO.MenuItems {
		_, err = tx.Exec(context.Background(), `
		INSERT INTO booking_menu_items (  
			booking_guid,
			menu_item_guid,
			type,
			title,
			price,
			quantity
		)
		VALUES ($1, $2, $3, $4, $5, $6)`,
			item.BookingGUID,
			item.MenuItemGUID,
			item.Type,
			item.Title,
			item.Price,
			item.Quantity,
		)
		if err != nil {
			return fmt.Errorf("error inserting booking menu item: %v", err)
		}
	}

	_, err = tx.Exec(context.Background(), `SELECT refresh_table_occupancy_for_venue($1)`, bookingDTO.VenueGUID)
	if err != nil {
		return fmt.Errorf("error refresh_table_occupancy_for_venue: %v", err)
	}

	return nil
}
func (m *BookingManager) GetNextEventForUser(userGUID uuid.UUID) (*bookingmodels.NextEventDTO, error) {
	row := m.db.Pool.QueryRow(context.Background(), `
			SELECT 
			    b.guid,
			    b.venue_guid,
			    b.user_guid,
			    b.performed_by_guid,
			    b.performed_by_name,
			    b.start_time,
			    v.name as venue_name,
			    v.short_address as venue_short_address,
			    b.guest_name,
			    b.guest_count,
			    b.status,
			    b.payment_guid,
			    b.amount,
			    b.payment_status,
			    b.paid_at
			FROM bookings b
			JOIN venues v on b.venue_guid = v.guid
			WHERE b.user_guid = $1 AND start_time > CURRENT_TIMESTAMP AND b.status NOT IN ('cancelled_user', 'cancelled_venue', 'finish')
			ORDER BY start_time ASC
			LIMIT 1;
			--ORDER BY v.seq;`, userGUID)

	var nextEvent bookingmodels.NextEventDTO

	err := row.Scan(
		&nextEvent.GUID,
		&nextEvent.VenueGUID,
		&nextEvent.UserGUID,
		&nextEvent.PerformedByGUID,
		&nextEvent.PerformedByName,
		&nextEvent.StartTime,
		&nextEvent.VenueName,
		&nextEvent.VenueShortAddress,
		&nextEvent.GuestName,
		&nextEvent.GuestCount,
		&nextEvent.Status,
		&nextEvent.PaymentGUID,
		&nextEvent.Amount,
		&nextEvent.PaymentStatus,
		&nextEvent.PaidAt,
	)
	if err != nil {
		return nil, err
	}

	return &nextEvent, nil
}
func (m *BookingManager) GetUserBookings(userGUID uuid.UUID, filter *bookingfilter.BookingFilter) ([]bookingmodels.BookingDTO, uint, error) {

	baseQuery := `
			FROM get_bookings_for_user($1)
			--WHERE deleted_at IS NULL 
    	`

	args := []interface{}{userGUID}
	argPos := 2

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
        SELECT 
			guid,
			venue_guid,
			venue_name,
			venue_short_address,
			promo_guid,
			user_guid,
			start_time,
			expected_end_time,
			actual_end_time,
			status, -- pending, confirmed, checked_in, finished, cancelled, no_show
			phone, --
			guest_name, --
			guest_count,
			special_request,
			performed_by_guid,
			performed_by_name,
		
			created_at,
			updated_at,
			deleted_at,
		
			amount,
			paid_at,
			payment_guid,
			payment_status,
			menu_items,
			tables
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

	var bookings []bookingmodels.BookingDTO

	for rows.Next() {
		var rawMenuItems json.RawMessage
		var rawTables json.RawMessage
		var booking bookingmodels.BookingDTO
		err = rows.Scan(
			&booking.GUID,
			&booking.VenueGUID,
			&booking.VenueName,
			&booking.VenueShortAddress,
			&booking.PromoGUID,
			&booking.UserGUID,
			&booking.StartTime,
			&booking.ExpectedEndTime,
			&booking.ActualEndTime,
			&booking.Status,
			&booking.Phone,
			&booking.GuestName,
			&booking.GuestCount,
			&booking.SpecialRequest,
			&booking.PerformedByGUID,
			&booking.PerformedByName,
			&booking.CreatedAt,
			&booking.UpdatedAt,
			&booking.DeletedAt,
			&booking.Amount,
			&booking.PaidAt,
			&booking.PaymentGUID,
			&booking.PaymentStatus,
			&rawMenuItems,
			&rawTables,
		)
		if err != nil {
			continue
		}

		err = json.Unmarshal(rawMenuItems, &booking.MenuItems)
		if err != nil {
			continue
		}
		err = json.Unmarshal(rawTables, &booking.Tables)
		if err != nil {
			continue
		}

		bookings = append(bookings, booking)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return bookings, total, nil
}
