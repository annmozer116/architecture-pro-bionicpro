package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/session"
)

type contextKey string

const userContextKey contextKey = "user"

func (h *Handler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Получаем sessionID из cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}

		// Валидируем сессию
		session, newCookie, err := h.service.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			if errors.Is(err, ErrSessionExpired) || errors.Is(err, ErrTokenRefreshFailed) {
				// Очищаем cookie если сессия истекла
				clearCookie := h.service.ClearSessionCookie()
				http.SetCookie(w, clearCookie)
				http.Error(w, "session expired", http.StatusUnauthorized)
			} else {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
			return
		}
		if newCookie != nil {
			http.SetCookie(w, newCookie)
			w.Header().Set("X-New-Session-Id", session.ID)
			w.Header().Set("X-Session-Rotated", "true")
		}

		// Добавляем пользователя в контекст
		ctx := context.WithValue(r.Context(), userContextKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// ProtectedHandler пример защищенного эндпоинта
func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userContextKey).(*session.Session)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Hello " + user.Username,
		"user_id": user.UserID,
	})
}
