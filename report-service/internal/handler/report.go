package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/annamozer/report-service/internal/middleware"
	"github.com/annamozer/report-service/internal/service"
)

const dateLayout = "2006-01-02"

type ReportHandler struct {
	clickhouseService *service.ClickHouseService
	s3Service         *service.S3Service
}

func NewReportHandler(chService *service.ClickHouseService, s3Service *service.S3Service) *ReportHandler {
	return &ReportHandler{
		clickhouseService: chService,
		s3Service:         s3Service,
	}
}

// GetReports returns mart data from ClickHouse for the authenticated user's prostheses (by email).
// Query params: start_date (YYYY-MM-DD), end_date (YYYY-MM-DD). Only rows where customer_email = user's email.
func (h *ReportHandler) GetReports(w http.ResponseWriter, r *http.Request) {
	userCtx, ok := middleware.GetUserFromContext(r)
	if !ok {
		http.Error(w, "user context not found", http.StatusInternalServerError)
		return
	}
	if !userCtx.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if userCtx.Email == "" {
		http.Error(w, "user email not available; cannot filter prostheses data", http.StatusForbidden)
		return
	}

	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	if startDateStr == "" || endDateStr == "" {
		http.Error(w, "query params start_date and end_date are required (YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	startDate, err := time.Parse(dateLayout, startDateStr)
	if err != nil {
		http.Error(w, "start_date must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	endDate, err := time.Parse(dateLayout, endDateStr)
	if err != nil {
		http.Error(w, "end_date must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	if endDate.Before(startDate) {
		http.Error(w, "end_date must be >= start_date", http.StatusBadRequest)
		return
	}

	// Normalize email for matching mart (ETL often stores lowercase)
	customerEmail := strings.ToLower(strings.TrimSpace(userCtx.Email))
	rows, err := h.clickhouseService.GetMartData(r.Context(), startDate, endDate, customerEmail)
	if err != nil {
		fmt.Printf("Error getting mart data for %s: %v\n", userCtx.Email, err)
		http.Error(w, "failed to get report data", http.StatusInternalServerError)
		return
	}

	if rows == nil {
		rows = []service.MartRow{}
	}

	response := map[string]interface{}{
		"user_id":    userCtx.UserID,
		"username":   userCtx.Username,
		"email":      userCtx.Email,
		"start_date": startDateStr,
		"end_date":   endDateStr,
		"data":       rows,
		"count":      len(rows),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

// GetReportFile returns a link to the report as a JSON file in S3 (CDN URL).
// If the report is not yet in S3, it is generated and saved, then the CDN link is returned.
// Report object key is masked: first 32 chars of SHA256(user_id + report_params + salt).
func (h *ReportHandler) GetReportFile(w http.ResponseWriter, r *http.Request) {
	userCtx, ok := middleware.GetUserFromContext(r)
	if !ok {
		http.Error(w, "user context not found", http.StatusInternalServerError)
		return
	}
	if !userCtx.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if userCtx.Email == "" {
		http.Error(w, "user email not available; cannot filter prostheses data", http.StatusForbidden)
		return
	}

	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	if startDateStr == "" || endDateStr == "" {
		http.Error(w, "query params start_date and end_date are required (YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	startDate, err := time.Parse(dateLayout, startDateStr)
	if err != nil {
		http.Error(w, "start_date must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	endDate, err := time.Parse(dateLayout, endDateStr)
	if err != nil {
		http.Error(w, "end_date must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	if endDate.Before(startDate) {
		http.Error(w, "end_date must be >= start_date", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	objectKey := h.s3Service.ReportObjectKey(userCtx.UserID, startDateStr, endDateStr)

	// Check if report already exists in S3
	exists, err := h.s3Service.Exists(ctx, objectKey)
	if err != nil {
		fmt.Printf("Error checking report in S3: %v\n", err)
		http.Error(w, "failed to check report", http.StatusInternalServerError)
		return
	}
	if exists {
		url := h.s3Service.CDNURL(objectKey)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ready": true,
			"url":   url,
		})
		return
	}

	// Generate report (same as GetReports)
	customerEmail := strings.ToLower(strings.TrimSpace(userCtx.Email))
	rows, err := h.clickhouseService.GetMartData(ctx, startDate, endDate, customerEmail)
	if err != nil {
		fmt.Printf("Error getting mart data for report file: %v\n", err)
		http.Error(w, "failed to generate report", http.StatusInternalServerError)
		return
	}
	if rows == nil {
		rows = []service.MartRow{}
	}

	payload := map[string]interface{}{
		"user_id":    userCtx.UserID,
		"username":   userCtx.Username,
		"email":      userCtx.Email,
		"start_date": startDateStr,
		"end_date":   endDateStr,
		"data":       rows,
		"count":      len(rows),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "failed to encode report", http.StatusInternalServerError)
		return
	}

	if err := h.s3Service.PutJSON(ctx, objectKey, body); err != nil {
		fmt.Printf("Error uploading report to S3: %v\n", err)
		http.Error(w, "failed to save report", http.StatusInternalServerError)
		return
	}

	url := h.s3Service.CDNURL(objectKey)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ready": true,
		"url":   url,
	})
}
