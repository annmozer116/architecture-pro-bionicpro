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

// responseWriterWithCookies wraps http.ResponseWriter and forwards Set-Cookie headers
// from auth-service (e.g. session rotation) before the first write.
type responseWriterWithCookies struct {
	http.ResponseWriter
	setCookies []string
	sentHeader bool
}

func (w *responseWriterWithCookies) flushCookies() {
	if w.sentHeader || len(w.setCookies) == 0 {
		return
	}
	for _, c := range w.setCookies {
		w.ResponseWriter.Header().Add("Set-Cookie", c)
	}
	w.sentHeader = true
}

func (w *responseWriterWithCookies) WriteHeader(code int) {
	w.flushCookies()
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriterWithCookies) Write(b []byte) (int, error) {
	w.flushCookies()
	return w.ResponseWriter.Write(b)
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

		// 2. Валидируем сессию через auth service (может вернуть Set-Cookie при ротации)
		userCtx, setCookies, err := c.validateSession(r.Context(), cookie.Value)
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

		// 3. Если auth сделал ротацию — передаём Set-Cookie клиенту через обёртку
		if len(setCookies) > 0 {
			w = &responseWriterWithCookies{ResponseWriter: w, setCookies: setCookies}
		}

		// 4. Добавляем user context в запрос
		ctx := context.WithValue(r.Context(), "user", userCtx)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// validateSession returns user context, any Set-Cookie headers from auth (e.g. after rotation), and error.
func (c *AuthClient) validateSession(ctx context.Context, sessionID string) (*UserContext, []string, error) {
	url := c.authServiceURL + "/api/validate"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Printf("[report-service session] new request error: %v", err)
		return nil, nil, err
	}

	req.AddCookie(&http.Cookie{Name: "session_id", Value: sessionID})

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("[report-service session] auth request error: %v", err)
		return nil, nil, err
	}
	defer resp.Body.Close()

	log.Printf("[report-service session] auth response status=%d", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("auth service returned %d", resp.StatusCode)
	}

	// Capture Set-Cookie from auth (session rotation) to forward to client
	var setCookies []string
	if v := resp.Header.Values("Set-Cookie"); len(v) > 0 {
		setCookies = v
		log.Printf("[report-service session] forwarding %d Set-Cookie header(s) to client (rotation)", len(setCookies))
	} else if v := resp.Header.Get("X-Set-Cookie"); v != "" {
		setCookies = []string{v}
		log.Printf("[report-service session] forwarding X-Set-Cookie to client (rotation)")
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
		return nil, nil, err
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
	}, setCookies, nil
}

// GetUserFromContext хелпер для получения user context
func GetUserFromContext(r *http.Request) (*UserContext, bool) {
	userCtx, ok := r.Context().Value("user").(*UserContext)
	return userCtx, ok
}
