package bookingservices

import (
	bookingdatabase "booking-service/db"
	bookingconfig "booking-service/internal/config"
	bookingmodels "booking-service/models"
	bookingfilter "booking-service/models/filter"
	bookingutils "booking-service/utils"
	"context"
	"fmt"
	"github.com/google/uuid"
	"log/slog"
)

type NotificationManager struct {
	db    *bookingdatabase.DB
	cfg   *bookingconfig.Config
	log   *slog.Logger
	utils *bookingutils.TokenUtils
}

func NewNotificationManager(
	db *bookingdatabase.DB,
	cfg *bookingconfig.Config,
	log *slog.Logger,
	utils *bookingutils.TokenUtils,
) *NotificationManager {
	return &NotificationManager{
		db:    db,
		cfg:   cfg,
		log:   log,
		utils: utils,
	}
}

func (m *NotificationManager) GetUserNotifications(userGUID uuid.UUID, filter *bookingfilter.NotificationFilter) ([]bookingmodels.Notification, uint, error) {

	baseQuery := `
			FROM notifications
				WHERE user_guid = $1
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
			user_guid,
			is_checked, -- pending, confirmed, checked_in, finished, cancelled, no_show
			title,
			type, -- cancel_booking, decline_booking etd...
			description,
			created_at
    ` + baseQuery

	dataQuery += fmt.Sprintf(" ORDER BY created_at DESC")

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

	var notifications []bookingmodels.Notification

	for rows.Next() {
		var notification bookingmodels.Notification
		err = rows.Scan(
			&notification.GUID,
			&notification.UserGUID,
			&notification.IsChecked,
			&notification.Title,
			&notification.Type,
			&notification.Description,
			&notification.CreatedAt,
		)
		if err != nil {
			continue
		}
		notifications = append(notifications, notification)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}
