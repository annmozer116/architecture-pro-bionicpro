package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// sessionIDPrefix returns first 8 chars for debug logs (avoid logging full secret).
func sessionIDPrefix(s string) string {
	if len(s) <= 8 {
		return "***"
	}
	return s[:8] + "..."
}

// ValidateSessionHandler - основной эндпоинт для бизнес-сервисов
func (h *Handler) ValidateSession(w http.ResponseWriter, r *http.Request) {
	log.Printf("[auth validate] request from %s", r.RemoteAddr)

	// 1. Получаем session_id из Cookie или Authorization header
	sessionID := extractSessionID(r)
	if sessionID == "" {
		log.Printf("[auth validate] no session_id in cookie or Authorization")
		http.Error(w, "session id required", http.StatusUnauthorized)
		return
	}
	log.Printf("[auth validate] session_id=%s validating", sessionIDPrefix(sessionID))

	// 2. Валидируем и ротируем если нужно
	session, newCookie, err := h.service.ValidateSession(
		r.Context(),
		sessionID,
	)

	if err != nil {
		if errors.Is(err, ErrSessionExpired) {
			log.Printf("[auth validate] session expired session_id=%s", sessionIDPrefix(sessionID))
			http.Error(w, "session expired", http.StatusUnauthorized)
		} else {
			log.Printf("[auth validate] validation failed session_id=%s err=%v", sessionIDPrefix(sessionID), err)
			http.Error(w, "validation failed", http.StatusInternalServerError)
		}
		return
	}

	log.Printf("[auth validate] valid user_id=%s username=%s email=%s rotated=%v",
		session.UserID, session.Username, session.Email, newCookie != nil)

	// 3. Готовим response с user context
	response := map[string]interface{}{
		"valid":      true,
		"user_id":    session.UserID,
		"username":   session.Username,
		"email":      session.Email,
		"session_id": session.ID,
		// "roles":      h.extractRoles(session.AccessToken), // Из токена или Keycloak
		"metadata": map[string]interface{}{
			"created_at":    session.CreatedAt,
			"last_activity": session.LastActivity,
			"expires_at":    session.ExpiresAt,
		},
	}

	// 4. Если была ротация, добавляем новый session_id
	if newCookie != nil {
		response["new_session_id"] = session.ID
		response["session_rotated"] = true

		// 5. Auth Service устанавливает новую cookie
		http.SetCookie(w, newCookie)

		// 6. Также возвращаем в заголовке для бизнес-сервисов
		w.Header().Set("X-New-Session-Id", session.ID)
		w.Header().Set("X-Set-Cookie", newCookie.String())
	}

	// 7. Business Service должен передать Set-Cookie клиенту
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Вспомогательная функция для извлечения session_id
func extractSessionID(r *http.Request) string {
	// 1. Пробуем из Cookie (основной способ для браузера)
	if cookie, err := r.Cookie("session_id"); err == nil {
		return cookie.Value
	}

	// 2. Пробуем из Authorization header (для API клиентов)
	if authHeader := r.Header.Get("Authorization"); authHeader != "" {
		if strings.HasPrefix(authHeader, "Session ") {
			return strings.TrimPrefix(authHeader, "Session ")
		}
	}

	// 3. Пробуем из query параметра (для websockets и т.д.)
	if sessionID := r.URL.Query().Get("session_id"); sessionID != "" {
		return sessionID
	}

	return ""
}

// CallbackHandler - обрабатывает callback от Keycloak
func (h *Handler) CallbackHandler(w http.ResponseWriter, r *http.Request) {
	// Извлекаем параметры из query string
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	errorParam := r.URL.Query().Get("error")

	if errorParam != "" {
		errorDesc := r.URL.Query().Get("error_description")
		http.Error(w, fmt.Sprintf("Keycloak error: %s - %s", errorParam, errorDesc),
			http.StatusBadRequest)
		return
	}

	if code == "" || state == "" {
		http.Error(w, "missing code or state parameter", http.StatusBadRequest)
		return
	}

	// Завершаем OAuth flow
	session, returnURL, err := h.service.HandleCallback(r.Context(), code, state)
	if err != nil {
		log.Printf("CallbackHandler: HandleCallback failed: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Устанавливаем session cookie
	cookie := h.service.GetSessionCookie(session.ID)

	http.SetCookie(w, cookie)

	// Редирект обратно в приложение
	http.Redirect(w, r, returnURL, http.StatusFound)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	returnURL := r.URL.Query().Get("return_url")
	if returnURL == "" {
		returnURL = "http://localhost:3000" // default
	}
	returnURL = "http://localhost:3000"

	authURL, err := h.service.StartOAuthFlow(returnURL)

	if err != nil {
		http.Error(w, "failed to start auth flow", http.StatusInternalServerError)
		return
	}

	// Редирект пользователя в Keycloak
	http.Redirect(w, r, authURL, http.StatusFound)

	// session, err := h.service.Login(r.Context(), req.Username, req.Password)
	// if err != nil {
	// 	if errors.Is(err, ErrInvalidCredentials) {
	// 		http.Error(w, "invalid credentials", http.StatusUnauthorized)
	// 	} else {
	// 		http.Error(w, "internal server error", http.StatusInternalServerError)
	// 	}
	// 	return
	// }

	// // Устанавливаем cookie
	// cookie := h.service.GetSessionCookie(session.ID)
	// http.SetCookie(w, cookie)

	// // Возвращаем информацию о пользователе
	// response := map[string]interface{}{
	// 	"user_id":    session.UserID,
	// 	"username":   session.Username,
	// 	"session_id": session.ID,
	// }

	// w.Header().Set("Content-Type", "application/json")
	// json.NewEncoder(w).Encode(response)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	// Получаем sessionID из cookie
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "not authenticated", http.StatusUnauthorized)
		return
	}

	// Выполняем логаут
	if err := h.service.Logout(r.Context(), cookie.Value); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// Очищаем cookie
	clearCookie := h.service.ClearSessionCookie()
	http.SetCookie(w, clearCookie)

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	// Пользователь должен быть уже аутентифицирован middleware
	// r1 := r.Context().Value(userContextKey)
	fmt.Print(userContextKey)
	sessionID := extractSessionID(r)

	session, newCookie, err := h.service.ValidateSession(
		r.Context(), sessionID,
	)
	if err != nil {
		if errors.Is(err, ErrSessionExpired) {
			http.Error(w, "Session expired", http.StatusUnauthorized)
		} else {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	response := map[string]interface{}{
		"user_id":  session.UserID,
		"username": session.Username,
		"email":    session.Email,
	}
	if newCookie != nil {
		http.SetCookie(w, newCookie)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
