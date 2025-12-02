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
)

type BookingController struct {
	bookingManager     *bookingservices.BookingManager
	tokenUtils         *bookingutils.TokenUtils
	httpAuthMiddleware *bookinghttpmiddleware.HTTPAuthMiddleware
}

func NewBookingController(httpAuthMiddleware *bookinghttpmiddleware.HTTPAuthMiddleware, tokenUtils *bookingutils.TokenUtils, bookingManager *bookingservices.BookingManager) *BookingController {
	return &BookingController{

		bookingManager:     bookingManager,
		tokenUtils:         tokenUtils,
		httpAuthMiddleware: httpAuthMiddleware,
	}
}
func (c *BookingController) RegisterController(router *mux.Router) {
	s := router.PathPrefix("/booking").Subrouter()
	s.Use(c.httpAuthMiddleware.JWTMiddleware)
	s.HandleFunc("/cancel/{booking_guid}", c.RequestCancelBooking).Methods("GET")
	s.HandleFunc("/transfer", c.RequestTransferBookingFromUser).Methods("POST")
	s.HandleFunc("/book", c.BookingFromUser).Methods("POST")
	s.HandleFunc("/next/event", c.GetNextEventForUser).Methods("GET")
	s.HandleFunc("/list", c.GetUserBookings).Methods("POST")
}

func (c *BookingController) RequestCancelBooking(w http.ResponseWriter, r *http.Request) {
	userGuid, ok := r.Context().Value("user_guid").(uuid.UUID)
	if !ok {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	bookingGUIDStr := mux.Vars(r)["booking_guid"]

	bookingGUID, err := uuid.Parse(bookingGUIDStr)
	if err != nil {
		http.Error(w, "Guid is not valid", http.StatusForbidden)
		return
	}

	err = c.bookingManager.RequestCancelBooking(userGuid, bookingGUID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
}
func (c *BookingController) RequestTransferBookingFromUser(w http.ResponseWriter, r *http.Request) {
	userGuid, ok := r.Context().Value("user_guid").(uuid.UUID)
	if !ok {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	var DTO bookingmodels.BookingTransfer
	err := json.NewDecoder(r.Body).Decode(&DTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = c.bookingManager.RequestTransferBookingFromUser(userGuid, &DTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
}
func (c *BookingController) BookingFromUser(w http.ResponseWriter, r *http.Request) {
	userGuid, ok := r.Context().Value("user_guid").(uuid.UUID)
	if !ok {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	var DTO bookingmodels.BookingDTO
	err := json.NewDecoder(r.Body).Decode(&DTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	DTO.UserGUID = userGuid

	err = c.bookingManager.BookingFromUser(&DTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
}
func (c *BookingController) GetNextEventForUser(w http.ResponseWriter, r *http.Request) {
	userGuid, ok := r.Context().Value("user_guid").(uuid.UUID)
	if !ok {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	result, err := c.bookingManager.GetNextEventForUser(userGuid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.Header().Set("Content-Type", "application/json")

			response := &bookingmodels.ApiResponse[interface{}, interface{}]{
				Data:        nil,
				Status:      "Success",
				Description: "User has not next event",
			}
			_ = json.NewEncoder(w).Encode(response)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := &bookingmodels.ApiResponse[bookingmodels.NextEventDTO, interface{}]{
		Data:   result,
		Status: "Success",
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
func (c *BookingController) GetUserBookings(w http.ResponseWriter, r *http.Request) {

	userGuid, ok := r.Context().Value("user_guid").(uuid.UUID)
	if !ok {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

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

	filter := &bookingfilter.BookingFilter{
		Limit:  limit,
		Offset: offset,
	}

	result, total, err := c.bookingManager.GetUserBookings(userGuid, filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := bookingmodels.PaginationResponse[bookingmodels.BookingDTO]{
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
