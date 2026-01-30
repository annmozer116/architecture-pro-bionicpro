package httpapi

func main() bool {
	return true
}

// import (
// 	"encoding/json"
// 	"net/http"
// 	"os"
// 	"time"

// 	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/keycloak"
// 	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/session"
// )

// const debugLogPath = "/Users/annamozer/Documents/VisualStudioProjects/ya-practicum/architecture-bionicpro/.cursor/debug.log"

// func debugLog(runId, hypothesisId, location, message string, data map[string]interface{}) {
// 	// #region agent log
// 	f, err := os.OpenFile(debugLogPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
// 	if err == nil {
// 		_ = json.NewEncoder(f).Encode(map[string]interface{}{
// 			"sessionId":    "debug-session",
// 			"runId":        runId,
// 			"hypothesisId": hypothesisId,
// 			"location":     location,
// 			"message":      message,
// 			"data":         data,
// 			"timestamp":    time.Now().UnixMilli(),
// 		})
// 		_ = f.Close()
// 	}
// 	// #endregion
// }

// // RegisterRoutes wires all HTTP endpoints for the auth service.
// // This is a thin shell delegating to the Keycloak client and session store.
// func RegisterRoutes(mux *http.ServeMux, kc keycloak.Client, sess session.Store) {
// 	register(mux, http.MethodGet, "/healthz", healthHandler)
// 	register(mux, http.MethodPost, "/auth/login", loginHandler(kc, sess))
// 	register(mux, http.MethodPost, "/auth/exchange-pkce", exchangePKCEHandler(kc, sess))
// 	register(mux, http.MethodPost, "/auth/refresh", refreshHandler(kc))
// 	register(mux, http.MethodPost, "/auth/introspect", introspectHandler(kc))
// }

// func healthHandler(w http.ResponseWriter, _ *http.Request) {
// 	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
// }

// type loginRequest struct {
// 	Username string `json:"username"`
// 	Password string `json:"password"`
// }

// type loginResponse struct {
// 	AccessToken string `json:"access_token"`
// 	SessionID   string `json:"session_id"`
// }

// func loginHandler(kc keycloak.Client, sessStore session.Store) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		if r.Method != http.MethodPost {
// 			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
// 			return
// 		}

// 		var req loginRequest
// 		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
// 			return
// 		}

// 		debugLog("run1", "H5", "internal/httpapi/routes.go:loginHandler", "login request received", map[string]interface{}{
// 			"hasUsername": req.Username != "",
// 			"hasPassword": req.Password != "",
// 		})

// 		tokens, err := kc.ExchangeCredentials(r.Context(), req.Username, req.Password)
// 		if err != nil {
// 			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication failed"})
// 			return
// 		}

// 		sess, err := sessStore.Create(tokens.AccessToken, tokens.RefreshToken)
// 		if err != nil {
// 			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "unable to create session"})
// 			return
// 		}

// 		// Set httpOnly session cookie linking to stored tokens.
// 		http.SetCookie(w, &http.Cookie{
// 			Name:     "bionicpro_session",
// 			Value:    sess.ID,
// 			Path:     "/",
// 			HttpOnly: true,
// 			SameSite: http.SameSiteLaxMode,
// 			// TODO: consider Secure=true when behind HTTPS/ingress.
// 			Expires: time.Now().Add(24 * time.Hour),
// 		})

// 		writeJSON(w, http.StatusOK, loginResponse{
// 			AccessToken: tokens.AccessToken,
// 			SessionID:   sess.ID,
// 		})
// 	}
// }

// type exchangePKCERequest struct {
// 	Code         string `json:"code"`
// 	CodeVerifier string `json:"code_verifier"`
// 	RedirectURI  string `json:"redirect_uri"`
// }

// func exchangePKCEHandler(kc keycloak.Client, sessStore session.Store) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		if r.Method != http.MethodPost {
// 			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
// 			return
// 		}

// 		var req exchangePKCERequest
// 		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
// 			return
// 		}

// 		if req.Code == "" || req.CodeVerifier == "" {
// 			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "code and code_verifier are required"})
// 			return
// 		}

// 		debugLog("run1", "H5", "internal/httpapi/routes.go:exchangePKCEHandler", "pkce exchange request received", map[string]interface{}{
// 			"hasCode":       req.Code != "",
// 			"verifierLen":   len(req.CodeVerifier),
// 			"hasRedirectUri": req.RedirectURI != "",
// 		})

// 		tokens, err := kc.ExchangeAuthorizationCode(r.Context(), req.Code, req.CodeVerifier, req.RedirectURI)
// 		if err != nil {
// 			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authorization code exchange failed"})
// 			return
// 		}

// 		sess, err := sessStore.Create(tokens.AccessToken, tokens.RefreshToken)
// 		if err != nil {
// 			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "unable to create session"})
// 			return
// 		}

// 		http.SetCookie(w, &http.Cookie{
// 			Name:     "bionicpro_session",
// 			Value:    sess.ID,
// 			Path:     "/",
// 			HttpOnly: true,
// 			SameSite: http.SameSiteLaxMode,
// 			Expires:  time.Now().Add(24 * time.Hour),
// 		})

// 		writeJSON(w, http.StatusOK, loginResponse{
// 			AccessToken: tokens.AccessToken,
// 			SessionID:   sess.ID,
// 		})
// 	}
// }

// type refreshRequest struct {
// 	RefreshToken string `json:"refresh_token"`
// }

// func refreshHandler(kc keycloak.Client) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		if r.Method != http.MethodPost {
// 			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
// 			return
// 		}

// 		var req refreshRequest
// 		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
// 			return
// 		}

// 		tokens, err := kc.RefreshTokens(r.Context(), req.RefreshToken)
// 		if err != nil {
// 			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "refresh failed"})
// 			return
// 		}

// 		writeJSON(w, http.StatusOK, tokens)
// 	}
// }

// type introspectRequest struct {
// 	AccessToken string `json:"access_token"`
// }

// func introspectHandler(kc keycloak.Client) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		if r.Method != http.MethodPost {
// 			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
// 			return
// 		}

// 		var req introspectRequest
// 		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
// 			return
// 		}

// 		active, err := kc.Introspect(r.Context(), req.AccessToken)
// 		if err != nil {
// 			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "introspection failed"})
// 			return
// 		}

// 		writeJSON(w, http.StatusOK, map[string]bool{"active": active})
// 	}
// }

// func writeJSON(w http.ResponseWriter, code int, v interface{}) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(code)
// 	_ = json.NewEncoder(w).Encode(v)
// }

// func register(mux *http.ServeMux, method, path string, handler http.HandlerFunc) {
// 	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
// 		if r.Method != method {
// 			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
// 			return
// 		}
// 		handler(w, r)
// 	})
// }
