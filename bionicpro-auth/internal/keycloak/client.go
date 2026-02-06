package keycloak

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/config"
)

func normalizeBaseURL(u string) string {
	return strings.TrimSuffix(u, "/")
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	// TokenType    string `json:"token_type"`
	// Scope        string `json:"scope"`
}

type UserInfo struct {
	Sub               string            `json:"sub"`
	Email             string            `json:"email"`
	Name              string            `json:"name"`
	PreferredUsername string            `json:"preferred_username"`
	GivenName         string            `json:"given_name"`
	FamilyName        string            `json:"family_name"`
	Attributes        map[string]string `json:"-"` // IdP attributes (e.g. yandex_id), populated from userinfo
}

var standardUserInfoKeys = map[string]bool{
	"sub": true, "email": true, "name": true, "preferred_username": true,
	"given_name": true, "family_name": true,
}

// userInfoFromMap builds UserInfo from Keycloak userinfo JSON (map). Custom IdP attributes
// (e.g. yandex_id from Identity Provider mappers) are put into Attributes; Keycloak often
// returns them as arrays, so we take the first element.
func userInfoFromMap(raw map[string]interface{}) UserInfo {
	u := UserInfo{}
	if v := raw["sub"]; v != nil {
		u.Sub, _ = v.(string)
	}
	if v := raw["email"]; v != nil {
		u.Email = attrValueToString(v)
	}
	if u.Email == "" && raw["mail"] != nil {
		u.Email = attrValueToString(raw["mail"])
	}
	if v := raw["name"]; v != nil {
		u.Name, _ = v.(string)
	}
	if v := raw["preferred_username"]; v != nil {
		u.PreferredUsername, _ = v.(string)
	}
	if v := raw["given_name"]; v != nil {
		u.GivenName, _ = v.(string)
	}
	if v := raw["family_name"]; v != nil {
		u.FamilyName, _ = v.(string)
	}
	u.Attributes = make(map[string]string)
	for k, val := range raw {
		if standardUserInfoKeys[k] || val == nil {
			continue
		}
		if k == "attributes" {
			if m, ok := val.(map[string]interface{}); ok {
				for ak, av := range m {
					if s := attrValueToString(av); s != "" {
						u.Attributes[ak] = s
					}
				}
			}
			continue
		}
		if s := attrValueToString(val); s != "" {
			u.Attributes[k] = s
		}
	}
	return u
}

func attrValueToString(val interface{}) string {
	switch v := val.(type) {
	case string:
		return v
	case []interface{}:
		if len(v) > 0 && v[0] != nil {
			return attrValueToString(v[0])
		}
		return ""
	case float64:
		return fmt.Sprintf("%.0f", v)
	default:
		return fmt.Sprint(val)
	}
}

// EmailFromToken decodes the JWT access token payload (no verify) and returns
// the email claim ("email" or "mail"). Used as fallback when session has no email stored.
func EmailFromToken(accessToken string) string {
	parts := strings.SplitN(accessToken, ".", 3)
	if len(parts) < 2 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims map[string]interface{}
	if json.Unmarshal(payload, &claims) != nil {
		return ""
	}
	if v := claims["email"]; v != nil {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	if v := claims["mail"]; v != nil {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return ""
}

// client is a minimal Keycloak HTTP client used by the HTTP handlers.
type Client struct {
	config             *config.KeycloakConfig
	httpClient         *http.Client
	tokenURL           string
	introspectEndpoint string
	userInfoURL        string
	authURL            string
}

// NewClient creates a new Keycloak client shell.
func NewClient(cfg *config.KeycloakConfig) *Client {
	base := normalizeBaseURL(cfg.URL)
	return &Client{
		config:             cfg,
		httpClient:         &http.Client{Timeout: 10 * time.Second},
		tokenURL:           fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", base, cfg.Realm),
		introspectEndpoint: fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token/introspect", base, cfg.Realm),
		// userInfoURL:        fmt.Sprintf("%s/realms/%s/protocol/openid-connect/userinfo", base, cfg.Realm),
		userInfoURL: "http://keycloak:8080/realms/reports-realm/protocol/openid-connect/userinfo",
		authURL:     fmt.Sprintf("%s/realms/%s/protocol/openid-connect/auth", "http://localhost:8080", cfg.Realm),
	}
}

// GetAuthorizationURL создает URL для OAuth2 авторизации с PKCE
func (c *Client) GetAuthorizationURL(redirectURI string, state string) string {
	params := url.Values{}
	params.Set("client_id", c.config.ClientID)
	params.Set("response_type", "code")
	params.Set("scope", "openid profile email")
	params.Set("redirect_uri", redirectURI)
	params.Set("state", state)

	return fmt.Sprintf("%s?%s", c.authURL, params.Encode())
}

func (c *Client) ExchangeCode(ctx context.Context, code, redirectURI string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("client_id", c.config.ClientID)
	data.Set("client_secret", c.config.ClientSecret)
	data.Set("redirect_uri", redirectURI)

	req, err := http.NewRequestWithContext(ctx, "POST", c.tokenURL,
		strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token exchange failed: POST %s returned %d %s: %s, %s", c.tokenURL, resp.StatusCode, body, strings.TrimSpace(string(body)), data.Encode())
	}

	var tokens TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		return nil, err
	}
	return &tokens, nil
}

func (c *Client) RefreshTokens(ctx context.Context, refreshToken string) (TokenResponse, error) {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {c.config.ClientID},
	}
	if c.config.ClientSecret != "" {
		form.Set("client_secret", c.config.ClientSecret)
	}

	return c.exchange(ctx, form)
}

func (c *Client) Introspect(ctx context.Context, accessToken string) (bool, error) {
	form := url.Values{
		"token":     {accessToken},
		"client_id": {c.config.ClientID},
	}
	if c.config.ClientSecret != "" {
		form.Set("client_secret", c.config.ClientSecret)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.introspectEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return false, fmt.Errorf("introspect request build failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("introspect request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return false, fmt.Errorf("introspect failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var payload struct {
		Active bool `json:"active"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false, fmt.Errorf("introspect decode failed: %w", err)
	}

	return payload.Active, nil
}

func (c *Client) exchange(ctx context.Context, form url.Values) (TokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return TokenResponse{}, fmt.Errorf("exchange request build failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return TokenResponse{}, fmt.Errorf("exchange request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return TokenResponse{}, fmt.Errorf("exchange failed: error %d: %s", resp.StatusCode, string(body))
	}

	var tokenResponse TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return TokenResponse{}, fmt.Errorf("exchange decode failed: %w", err)
	}

	return tokenResponse, nil
}

func (c *Client) GetUserInfo(ctx context.Context, accessToken string) (UserInfo, error) {
	if accessToken == "" {
		return UserInfo{}, fmt.Errorf("user info failed: access token is empty")
	}

	log.Printf("get user info: POST %s access token %s", c.userInfoURL, accessToken)

	req, err := http.NewRequestWithContext(ctx, "GET", c.userInfoURL, nil)
	if err != nil {
		return UserInfo{}, fmt.Errorf("user info request build failed: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	log.Printf("building done")
	log.Printf(req.Header.Get("Authorization"))

	log.Printf("START:" + req.Header.Get("Authorization") + "STOP")
	log.Printf(c.userInfoURL)

	// Декодируйте токен для отладки (без проверки подписи)
	if len(accessToken) > 100 {
		parts := strings.Split(accessToken, ".")
		if len(parts) >= 2 {
			// Декодируем payload
			payload, err := base64.RawStdEncoding.DecodeString(parts[1])
			if err == nil {
				var claims map[string]interface{}
				if json.Unmarshal(payload, &claims) == nil {
					log.Printf("Token claims: iss=%v, aud=%v, realm=%v",
						claims["iss"], claims["aud"], claims["realm"])
				}
			}
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("ERROR: resp, err := c.httpClient.Do(req)")
		return UserInfo{}, fmt.Errorf("user info request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("ERROR: resp.StatusCode != http.StatusOK")
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return UserInfo{}, fmt.Errorf("user info failed: error %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return UserInfo{}, fmt.Errorf("user info read body failed: %w", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return UserInfo{}, fmt.Errorf("user info decode failed: %w", err)
	}
	userInfo := userInfoFromMap(raw)
	log.Printf("GetUserInfo response: sub=%s preferred_username=%s email=%s given_name=%s family_name=%s attributes=%v",
		userInfo.Sub, userInfo.PreferredUsername, userInfo.Email, userInfo.GivenName, userInfo.FamilyName, userInfo.Attributes)
	return userInfo, nil
}

func (c *Client) Logout(ctx context.Context, refreshToken string) error {
	form := url.Values{
		"client_id":     {c.config.ClientID},
		"refresh_token": {refreshToken},
	}
	if c.config.ClientSecret != "" {
		form.Set("client_secret", c.config.ClientSecret)
	}
	url := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/logout", c.config.URL, c.config.Realm)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("logout request build failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("logout request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("logout failed: error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
