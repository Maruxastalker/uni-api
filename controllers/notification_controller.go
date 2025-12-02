package bookingcontrollers

import (
	bookinghttpmiddleware "booking-service/internal/app/http/middleware"
	bookingmodels "booking-service/models"
	bookingfilter "booking-service/models/filter"
	bookingservices "booking-service/services"
	bookingutils "booking-service/utils"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"math"
	"net/http"
	"strconv"
)

type NotificationController struct {
	notificationManager *bookingservices.NotificationManager
	tokenUtils          *bookingutils.TokenUtils
	httpAuthMiddleware  *bookinghttpmiddleware.HTTPAuthMiddleware
}

func NewNotificationController(httpAuthMiddleware *bookinghttpmiddleware.HTTPAuthMiddleware, tokenUtils *bookingutils.TokenUtils, notificationManager *bookingservices.NotificationManager) *NotificationController {
	return &NotificationController{
		notificationManager: notificationManager,
		tokenUtils:          tokenUtils,
		httpAuthMiddleware:  httpAuthMiddleware,
	}
}
func (c *NotificationController) RegisterController(router *mux.Router) {
	s := router.PathPrefix("/notification").Subrouter()
	s.Use(c.httpAuthMiddleware.JWTMiddleware)
	s.HandleFunc("/list", c.GetNotifications).Methods("POST")
}

func (c *NotificationController) GetNotifications(w http.ResponseWriter, r *http.Request) {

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

	filter := &bookingfilter.NotificationFilter{
		Limit:  limit,
		Offset: offset,
	}

	result, total, err := c.notificationManager.GetUserNotifications(userGuid, filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := bookingmodels.PaginationResponse[bookingmodels.Notification]{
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
