package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type UserContext struct {
	UserID    string   `json:"user_id"`
	Username  string   `json:"username"`
	Email     string   `json:"email"` // for filtering mart by customer_email (prostheses by user)
	Valid     bool     `json:"valid"`
	SessionID string   `json:"session_id"`
	Roles     []string `json:"roles"`
}

type AuthClient struct {
	authServiceURL string
	httpClient     *http.Client
}

func NewAuthClient(authServiceURL string) *AuthClient {
	return &AuthClient{
		authServiceURL: authServiceURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// sessionIDPrefix returns first 8 chars for debug logs (avoid logging full secret).
func sessionIDPrefix(s string) string {
	if len(s) <= 8 {
		return "***"
	}
	return s[:8] + "..."
}

func (c *AuthClient) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[report-service session] validation request path=%s", r.URL.Path)

		// 1. Извлекаем session_id из cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			log.Printf("[report-service session] no session_id cookie: %v", err)
			http.Error(w, "session id required", http.StatusUnauthorized)
			return
		}
		log.Printf("[report-service session] cookie present, session_id=%s calling auth %s/api/validate",
			sessionIDPrefix(cookie.Value), c.authServiceURL)

		// 2. Валидируем сессию через auth service
		userCtx, err := c.validateSession(r.Context(), cookie.Value)
		if err != nil {
			log.Printf("[report-service session] validate failed: %v", err)
			http.Error(w, "invalid session", http.StatusUnauthorized)
			return
		}
		if !userCtx.Valid {
			log.Printf("[report-service session] auth returned valid=false")
			http.Error(w, "invalid session", http.StatusUnauthorized)
			return
		}
		log.Printf("[report-service session] valid user_id=%s username=%s email=%s",
			userCtx.UserID, userCtx.Username, userCtx.Email)

		// 3. Добавляем user context в запрос
		ctx := context.WithValue(r.Context(), "user", userCtx)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (c *AuthClient) validateSession(ctx context.Context, sessionID string) (*UserContext, error) {
	url := c.authServiceURL + "/api/validate"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Printf("[report-service session] new request error: %v", err)
		return nil, err
	}

	req.AddCookie(&http.Cookie{Name: "session_id", Value: sessionID})

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("[report-service session] auth request error: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	log.Printf("[report-service session] auth response status=%d", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned %d", resp.StatusCode)
	}

	var result struct {
		Valid     bool     `json:"valid"`
		UserID    string   `json:"user_id"`
		Username  string   `json:"username"`
		Email     string   `json:"email"`
		SessionID string   `json:"session_id"`
		Roles     []string `json:"roles"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("[report-service session] decode response error: %v", err)
		return nil, err
	}

	log.Printf("[report-service session] decoded valid=%v user_id=%s username=%s",
		result.Valid, result.UserID, result.Username)
	return &UserContext{
		UserID:    result.UserID,
		Username:  result.Username,
		Email:     result.Email,
		Valid:     result.Valid,
		SessionID: result.SessionID,
		Roles:     result.Roles,
	}, nil
}

// GetUserFromContext хелпер для получения user context
func GetUserFromContext(r *http.Request) (*UserContext, bool) {
	userCtx, ok := r.Context().Value("user").(*UserContext)
	return userCtx, ok
}
