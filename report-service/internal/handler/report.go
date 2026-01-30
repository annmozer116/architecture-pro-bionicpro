package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/annamozer/report-service/internal/middleware"
	"github.com/annamozer/report-service/internal/service"
)

type ReportHandler struct {
	clickhouseService *service.ClickHouseService
}

func NewReportHandler(chService *service.ClickHouseService) *ReportHandler {
	return &ReportHandler{
		clickhouseService: chService,
	}
}

func (h *ReportHandler) GetReports(w http.ResponseWriter, r *http.Request) {
	// 1. Получаем user context из middleware
	userCtx, ok := middleware.GetUserFromContext(r)
	if !ok {
		http.Error(w, "user context not found", http.StatusInternalServerError)
		return
	}

	// 2. Проверяем что пользователь аутентифицирован
	if !userCtx.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// 3. Получаем user_id из контекста (уже проверен auth service)
	userID := userCtx.UserID

	// 4. Проверяем что запрашивает свои отчеты (дополнительная защита)
	// Можно добавить проверку по query параметру если нужно
	requestedUserID := r.URL.Query().Get("user_id")
	if requestedUserID != "" && requestedUserID != userID {
		http.Error(w, "access denied: can only view your own reports", http.StatusForbidden)
		return
	}

	// 5. Запрашиваем отчеты из ClickHouse
	reports, err := h.clickhouseService.GetUserReport(r.Context(), userID)
	if err != nil {
		fmt.Printf("Error getting reports for user %s: %v\n", userID, err)
		http.Error(w, "failed to get reports", http.StatusInternalServerError)
		return
	}

	// 6. Если отчетов нет, возвращаем пустой массив
	if reports == nil {
		reports = []service.Report{}
	}

	// 7. Формируем ответ
	response := map[string]interface{}{
		"user_id": userID,
		"reports": reports,
		"count":   len(reports),
		"user": map[string]interface{}{
			"id":       userCtx.UserID,
			"username": userCtx.Username,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

// GetReportByID - получить конкретный отчет по ID
func (h *ReportHandler) GetReportByID(w http.ResponseWriter, r *http.Request) {
	userCtx, ok := middleware.GetUserFromContext(r)
	if !ok || !userCtx.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// Извлекаем report_id из URL (нужен роутер с параметрами)
	// reportID := mux.Vars(r)["id"]

	// Здесь будет логика получения конкретного отчета
	// с проверкой что он принадлежит userCtx.UserID
}
