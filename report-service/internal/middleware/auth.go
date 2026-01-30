package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type UserContext struct {
	UserID    string   `json:"user_id"`
	Username  string   `json:"username"`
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

func (c *AuthClient) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Извлекаем session_id из cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "session id required", http.StatusUnauthorized)
			return
		}

		// 2. Валидируем сессию через auth service
		userCtx, err := c.validateSession(r.Context(), cookie.Value)
		if err != nil || !userCtx.Valid {
			http.Error(w, "invalid session", http.StatusUnauthorized)
			return
		}

		// 3. Добавляем user context в запрос
		ctx := context.WithValue(r.Context(), "user", userCtx)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (c *AuthClient) validateSession(ctx context.Context, sessionID string) (*UserContext, error) {
	req, err := http.NewRequestWithContext(ctx, "GET",
		c.authServiceURL+"/api/validate", nil)
	if err != nil {
		return nil, err
	}

	req.AddCookie(&http.Cookie{Name: "session_id", Value: sessionID})

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned %d", resp.StatusCode)
	}

	var result struct {
		Valid     bool     `json:"valid"`
		UserID    string   `json:"user_id"`
		Username  string   `json:"username"`
		SessionID string   `json:"session_id"`
		Roles     []string `json:"roles"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &UserContext{
		UserID:    result.UserID,
		Username:  result.Username,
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
