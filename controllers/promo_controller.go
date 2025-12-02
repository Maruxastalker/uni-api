package bookingcontrollers

import (
	bookinghttpmiddleware "booking-service/internal/app/http/middleware"
	bookingmodels "booking-service/models"
	bookingfilter "booking-service/models/filter"
	bookingservices "booking-service/services"
	bookingutils "booking-service/utils"
	"encoding/json"
	"github.com/gorilla/mux"
	"math"
	"net/http"
	"strconv"
)

type PromoController struct {
	promoManager       *bookingservices.PromoManager
	tokenUtils         *bookingutils.TokenUtils
	httpAuthMiddleware *bookinghttpmiddleware.HTTPAuthMiddleware
}

func NewPromoController(httpAuthMiddleware *bookinghttpmiddleware.HTTPAuthMiddleware, tokenUtils *bookingutils.TokenUtils, promoManager *bookingservices.PromoManager) *PromoController {
	return &PromoController{
		promoManager:       promoManager,
		tokenUtils:         tokenUtils,
		httpAuthMiddleware: httpAuthMiddleware,
	}
}
func (c *PromoController) RegisterController(router *mux.Router) {
	s := router.PathPrefix("/promo").Subrouter()
	s.Use(c.httpAuthMiddleware.JWTMiddleware)
	s.HandleFunc("/top", c.GetPublicMainPromotionTop).Methods("GET")
	s.HandleFunc("/top/center", c.GetPublicMainPromotionTopCenter).Methods("GET")
	s.HandleFunc("/list", c.GetPublicMainPromotionList).Methods("POST")
}

func (c *PromoController) GetPublicMainPromotionTop(w http.ResponseWriter, r *http.Request) {

	result, err := c.promoManager.GetPublicMainPromotionTop()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := bookingmodels.PaginationResponse[bookingmodels.Promotion]{
		Data: result,
		Pagination: bookingmodels.PaginationData{
			Limit:  4,
			Total:  4,
			Offset: 0,
			Page:   1,
			Pages:  1,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

}
func (c *PromoController) GetPublicMainPromotionTopCenter(w http.ResponseWriter, r *http.Request) {

	result, err := c.promoManager.GetPublicMainPromotionTopCenter()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := bookingmodels.PaginationResponse[bookingmodels.Promotion]{
		Data: result,
		Pagination: bookingmodels.PaginationData{
			Limit:  4,
			Total:  4,
			Offset: 0,
			Page:   1,
			Pages:  1,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
func (c *PromoController) GetPublicMainPromotionList(w http.ResponseWriter, r *http.Request) {

	pageStr := r.URL.Query().Get("page")
	offsetStr := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")

	page := uint(1)
	offset := uint(0)
	limit := uint(20)

	if limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
			limit = uint(v)
		}
	}

	if pageStr != "" {
		if v, err := strconv.Atoi(pageStr); err == nil && v > 0 {
			page = uint(v)
			offset = (page - 1) * limit
		}
	} else if offsetStr != "" {
		if v, err := strconv.Atoi(offsetStr); err == nil && v > 0 {
			page = uint(v)/limit + 1
			offset = uint(v)
		}
	}

	filter := &bookingfilter.PromoFilter{
		Limit:  limit,
		Offset: offset,
	}

	result, total, err := c.promoManager.GetPublicMainPromotionList(filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := bookingmodels.PaginationResponse[bookingmodels.Promotion]{
		Data: result,
		Pagination: bookingmodels.PaginationData{
			Limit:  limit,
			Total:  total,
			Offset: offset,
			Page:   page,
			Pages:  uint(math.Ceil(float64(total) / float64(limit))),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
