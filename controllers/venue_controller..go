package bookingcontrollers

import (
	bookinghttpmiddleware "booking-service/internal/app/http/middleware"
	bookingmodels "booking-service/models"
	bookingfilter "booking-service/models/filter"
	bookingservices "booking-service/services"
	bookingutils "booking-service/utils"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"math"
	"net/http"
	"strconv"
	"time"
)

type VenueController struct {
	venueManager       *bookingservices.VenueManager
	tokenUtils         *bookingutils.TokenUtils
	httpAuthMiddleware *bookinghttpmiddleware.HTTPAuthMiddleware
}

func NewVenueController(httpAuthMiddleware *bookinghttpmiddleware.HTTPAuthMiddleware, tokenUtils *bookingutils.TokenUtils, venueManager *bookingservices.VenueManager) *VenueController {
	return &VenueController{
		venueManager:       venueManager,
		tokenUtils:         tokenUtils,
		httpAuthMiddleware: httpAuthMiddleware,
	}
}
func (c *VenueController) RegisterController(router *mux.Router) {
	s := router.PathPrefix("/venue").Subrouter()
	s.Use(c.httpAuthMiddleware.JWTMiddleware)
	s.HandleFunc("/get/{guid}", c.GetPublicVenueByGuid).Methods("GET")
	s.HandleFunc("/list", c.GetPublicVenuesList).Methods("POST")
	s.HandleFunc("/list/map", c.GetPublicVenuesMapList).Methods("POST")
	s.HandleFunc("/tables/availability/{venue_guid}", c.GetPublicAvailabilityTables).Methods("GET")
	s.HandleFunc("/hall/{venue_guid}", c.GetPublicVenueHallMaps).Methods("GET")
	s.HandleFunc("/menu/{venue_guid}", c.GetPublicVenueMenu).Methods("GET")
}

func (c *VenueController) GetPublicVenueByGuid(w http.ResponseWriter, r *http.Request) {

	venueGUIDStr := mux.Vars(r)["guid"]

	venueGUID, err := uuid.Parse(venueGUIDStr)
	if err != nil {
		http.Error(w, "Guid is not valid", http.StatusForbidden)
		return
	}

	result, err := c.venueManager.GetPublicVenueByGuid(venueGUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.Header().Set("Content-Type", "application/json")

			response := &bookingmodels.ApiResponse[interface{}, interface{}]{
				Data:        nil,
				Status:      "Success",
				Description: "Venue has not found",
			}
			_ = json.NewEncoder(w).Encode(response)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := &bookingmodels.ApiResponse[bookingmodels.VenueDTO, interface{}]{
		Data:   result,
		Status: "Success",
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

}
func (c *VenueController) GetPublicVenuesList(w http.ResponseWriter, r *http.Request) {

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

	filter := &bookingfilter.VenueFilter{
		Limit:  limit,
		Offset: offset,
	}

	result, total, err := c.venueManager.GetPublicVenuesList(filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := bookingmodels.PaginationResponse[bookingmodels.VenueDTO]{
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
func (c *VenueController) GetPublicVenuesMapList(w http.ResponseWriter, r *http.Request) {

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

	filter := &bookingfilter.VenueFilter{
		Limit:  limit,
		Offset: offset,
	}

	result, total, err := c.venueManager.GetPublicVenuesList(filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := bookingmodels.PaginationResponse[bookingmodels.VenueDTO]{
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
func (c *VenueController) GetPublicAvailabilityTables(w http.ResponseWriter, r *http.Request) {
	venueGUIDStr := mux.Vars(r)["venue_guid"]

	venueGUID, err := uuid.Parse(venueGUIDStr)
	if err != nil {
		http.Error(w, "Guid is not valid", http.StatusForbidden)
		return
	}

	timeStr := r.URL.Query().Get("request_time")

	requestTime := time.Now()

	if timeStr != "" {
		if v, err := time.Parse(time.RFC3339, timeStr); err == nil {
			requestTime = v.Local()
		}
	}

	result, err := c.venueManager.GetPublicAvailabilityTables(venueGUID, &requestTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.Header().Set("Content-Type", "application/json")

			res := make([]interface{}, 0)
			response := &bookingmodels.ApiResponse[[]interface{}, interface{}]{
				Data:        &res,
				Status:      "Success",
				Description: "Venue availability table has not items",
			}
			_ = json.NewEncoder(w).Encode(response)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := &bookingmodels.ApiResponse[[]bookingmodels.Availability, interface{}]{
		Data:   &result,
		Status: "Success",
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

}
func (c *VenueController) GetPublicVenueHallMaps(w http.ResponseWriter, r *http.Request) {
	venueGUIDStr := mux.Vars(r)["venue_guid"]

	venueGUID, err := uuid.Parse(venueGUIDStr)
	if err != nil {
		http.Error(w, "Guid is not valid", http.StatusForbidden)
		return
	}

	result, err := c.venueManager.GetPublicVenueHallMaps(venueGUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.Header().Set("Content-Type", "application/json")

			res := make([]interface{}, 0)
			response := &bookingmodels.ApiResponse[[]interface{}, interface{}]{
				Data:        &res,
				Status:      "Success",
				Description: "Venue has not zones",
			}
			_ = json.NewEncoder(w).Encode(response)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := &bookingmodels.ApiResponse[[]bookingmodels.VenueZoneDTO, interface{}]{
		Data:   &result,
		Status: "Success",
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

}
func (c *VenueController) GetPublicVenueMenu(w http.ResponseWriter, r *http.Request) {
	venueGUIDStr := mux.Vars(r)["venue_guid"]

	venueGUID, err := uuid.Parse(venueGUIDStr)
	if err != nil {
		http.Error(w, "Guid is not valid", http.StatusForbidden)
		return
	}

	timeStr := r.URL.Query().Get("request_time")

	requestTime := time.Now()

	if timeStr != "" {
		if v, err := time.Parse(time.RFC3339, timeStr); err == nil {
			requestTime = v.Local()
		}
	}

	result, err := c.venueManager.GetPublicVenueMenu(venueGUID, &requestTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.Header().Set("Content-Type", "application/json")

			res := make([]interface{}, 0)
			response := &bookingmodels.ApiResponse[[]interface{}, interface{}]{
				Data:        &res,
				Status:      "Success",
				Description: "Venue menu has not item",
			}
			_ = json.NewEncoder(w).Encode(response)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := &bookingmodels.ApiResponse[[]bookingmodels.MenuCategoryDTO, interface{}]{
		Data:   &result,
		Status: "Success",
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
