package bookingservices

import (
	bookingdatabase "booking-service/db"
	bookingconfig "booking-service/internal/config"
	bookingmodels "booking-service/models"
	bookingfilter "booking-service/models/filter"
	bookingutils "booking-service/utils"
	"context"
	"fmt"
	"log/slog"
)

type PromoManager struct {
	db    *bookingdatabase.DB
	cfg   *bookingconfig.Config
	log   *slog.Logger
	utils *bookingutils.TokenUtils
}

func NewPromoManager(
	db *bookingdatabase.DB,
	cfg *bookingconfig.Config,
	log *slog.Logger,
	utils *bookingutils.TokenUtils,
) *PromoManager {
	return &PromoManager{
		db:    db,
		cfg:   cfg,
		log:   log,
		utils: utils,
	}
}

func (m *PromoManager) GetPublicMainPromotionTop() ([]bookingmodels.Promotion, error) {
	rows, err := m.db.Pool.Query(context.Background(), `
				SELECT 
					guid,
					venue_guid,
					start_time,
					end_time,
					status,
					seq,
					title,
					type,
					description,
					first_title,
					two_title,
					three_title,
					image_url
				FROM promotions
					WHERE deleted_at IS NULL 
						AND type = 'main_top' 
						AND status = 'active'
						AND start_time < CURRENT_TIMESTAMP
						AND end_time > CURRENT_TIMESTAMP
				ORDER BY seq DESC
				LIMIT 4
				`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var promotions []bookingmodels.Promotion

	for rows.Next() {
		var promotion bookingmodels.Promotion
		err = rows.Scan(
			&promotion.GUID,
			&promotion.VenueGUID,
			&promotion.StartTime,
			&promotion.EndTime,
			&promotion.Status,
			&promotion.Seq,
			&promotion.Title,
			&promotion.Type,
			&promotion.Description,
			&promotion.FirstTitle,
			&promotion.TwoTitle,
			&promotion.ThreeTitle,
			&promotion.ImageUrl,
		)
		if err != nil {
			continue
		}
		promotions = append(promotions, promotion)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return promotions, nil
}
func (m *PromoManager) GetPublicMainPromotionTopCenter() ([]bookingmodels.Promotion, error) {

	rows, err := m.db.Pool.Query(context.Background(), `
				SELECT 
					guid,
					venue_guid,
					start_time,
					end_time,
					status,
					seq,
					title,
					type,
					description,
					image_url
				FROM promotions
					WHERE deleted_at IS NULL 
						AND type = 'main_center' 
						AND status = 'active'
						AND start_time < CURRENT_TIMESTAMP
						AND end_time > CURRENT_TIMESTAMP
				ORDER BY seq DESC
				LIMIT 5
				`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var promotions []bookingmodels.Promotion

	for rows.Next() {
		var promotion bookingmodels.Promotion
		err = rows.Scan(
			&promotion.GUID,
			&promotion.VenueGUID,
			&promotion.StartTime,
			&promotion.EndTime,
			&promotion.Status,
			&promotion.Seq,
			&promotion.Title,
			&promotion.Type,
			&promotion.Description,
			&promotion.ImageUrl,
		)
		if err != nil {
			continue
		}
		promotions = append(promotions, promotion)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return promotions, nil
}
func (m *PromoManager) GetPublicMainPromotionList(filter *bookingfilter.PromoFilter) ([]bookingmodels.Promotion, uint, error) {

	baseQuery := `
			FROM promotions
			WHERE deleted_at IS NULL 
				AND type = 'promos' 
				AND status = 'active'
				AND start_time < CURRENT_TIMESTAMP
				AND end_time > CURRENT_TIMESTAMP
    	`

	args := make([]interface{}, 0)
	argPos := 1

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
			start_time,
			end_time,
			status,
			seq,
			title,
			type,
			description,
			image_url
    ` + baseQuery

	dataQuery += fmt.Sprintf(" ORDER BY seq DESC")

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

	var promotions []bookingmodels.Promotion

	for rows.Next() {
		var promotion bookingmodels.Promotion
		err = rows.Scan(
			&promotion.GUID,
			&promotion.VenueGUID,
			&promotion.StartTime,
			&promotion.EndTime,
			&promotion.Status,
			&promotion.Seq,
			&promotion.Title,
			&promotion.Type,
			&promotion.Description,
			&promotion.ImageUrl,
		)
		if err != nil {
			continue
		}
		promotions = append(promotions, promotion)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return promotions, total, nil
}
