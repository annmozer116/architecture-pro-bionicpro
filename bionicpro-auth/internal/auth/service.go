package auth

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/keycloak"
	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/session"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrSessionExpired     = errors.New("session expired")
	ErrTokenRefreshFailed = errors.New("token refresh failed")
)

type Service struct {
	keycloakClient *keycloak.Client
	sessionStore   session.Store
	sessionConfig  struct {
		cookieName   string
		cookieDomain string
		secure       bool
		httpOnly     bool
		maxAge       int
	}
	redirectURI string
}

func NewService(kcClient *keycloak.Client, store session.Store, cookieName, cookieDomain string, secure, httpOnly bool, maxAge int, redirectURI string) *Service {
	if redirectURI == "" {
		redirectURI = "http://localhost:3000/api/auth/callback"
	}
	return &Service{
		keycloakClient: kcClient,
		sessionStore:   store,
		redirectURI:    redirectURI,
		sessionConfig: struct {
			cookieName   string
			cookieDomain string
			secure       bool
			httpOnly     bool
			maxAge       int
		}{
			cookieName:   cookieName,
			cookieDomain: cookieDomain,
			secure:       secure,
			httpOnly:     httpOnly,
			maxAge:       maxAge,
		},
	}
}

func (s *Service) StartOAuthFlow(returnURL string) (string, error) {
	// 1. Генерируем state (CSRF защита)
	state := generateRandomString(32)

	// 2. Сохраняем state и returnURL в temporary store
	// (чтобы проверить на callback и знать куда редиректить)
	s.sessionStore.SaveState(state, returnURL, 5*time.Minute)

	// TODO надо ли подставить параметры?

	// 3. Строим OAuth URL
	authURL := s.keycloakClient.GetAuthorizationURL(s.redirectURI, state)

	return authURL, nil
}

// HandleCallback обрабатывает callback от Keycloak
func (s *Service) HandleCallback(ctx context.Context, code, state string) (*session.Session, string, error) {
	// 1. Валидируем state (CSRF защита)
	returnURL, err := s.sessionStore.GetReturnURL(state)
	if err != nil {
		return nil, "", fmt.Errorf("invalid or expired state")
	}

	// 2. Удаляем использованный state
	s.sessionStore.DeleteState(state)

	// 3. Обмениваем authorization code на токены
	// БЕЗ PKCE - используем client_secret
	tokens, err := s.keycloakClient.ExchangeCode(
		ctx,
		code,
		s.redirectURI,
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to exchange code: %w", err)
	}

	// 4. Получаем информацию о пользователе
	userInfo, err := s.keycloakClient.GetUserInfo(ctx, tokens.AccessToken)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get user info: %w", err)
	}

	// 5. Создаем сессию
	sess, err := s.sessionStore.Create(
		ctx,
		tokens.AccessToken,
		tokens.RefreshToken,
		userInfo.Sub,
		userInfo.PreferredUsername,
		tokens.ExpiresIn,
	)

	if err != nil {
		return nil, "", fmt.Errorf("failed to create session: %w", err)
	}

	return sess, returnURL, nil
}

// func (s *Service) Login(ctx context.Context, username, password string) (*session.Session, error) {
// 	// Получаем токены от Keycloak
// 	tokens, err := s.keycloakClient.ExchangeCredentials(ctx, username, password)
// 	if err != nil {
// 		return nil, ErrInvalidCredentials
// 	}

// 	// Получаем информацию о пользователе
// 	userInfo, err := s.keycloakClient.GetUserInfo(ctx, tokens.AccessToken)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to get user info: %w", err)
// 	}

// 	// Создаем сессию
// 	session, err := s.sessionStore.Create(ctx,
// 		tokens.AccessToken,
// 		tokens.RefreshToken,
// 		userInfo.Sub,
// 		userInfo.PreferredUsername,
// 		tokens.ExpiresIn)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to create session: %w", err)
// 	}

// 	return session, nil
// }

func (s *Service) ValidateSession(ctx context.Context, sessionID string) (*session.Session, *http.Cookie, error) {
	// Получаем сессию
	currentSess, err := s.sessionStore.Get(ctx, sessionID, true)
	if err != nil {
		return nil, nil, ErrSessionExpired
	}

	var newCookie *http.Cookie
	var sess *session.Session

	// 4. Ротируем сессию
	newSession, err := s.sessionStore.Rotate(ctx, sessionID)
	if err != nil {
		// Если ротация не удалась, возвращаем старую сессию
		log.Printf("Rotation failed, using old session: %v", err)
		sess = currentSess
	} else {
		sess = newSession
		newCookie = s.GetSessionCookie(newSession.ID)
	}

	// Проверяем не истек ли access_token
	if time.Now().After(sess.ExpiresAt) {
		// Пытаемся обновить токены
		newTokens, err := s.keycloakClient.RefreshTokens(ctx, sess.RefreshToken)
		if err != nil {
			// Удаляем сессию если refresh не удался
			s.sessionStore.Delete(ctx, sessionID)
			return nil, nil, ErrTokenRefreshFailed
		}

		// Обновляем токены в сессии
		if err := s.sessionStore.UpdateTokens(ctx, sessionID,
			newTokens.AccessToken,
			newTokens.RefreshToken,
			newTokens.ExpiresIn); err != nil {
			return nil, nil, err
		}

		// Обновляем информацию в возвращаемой сессии
		sess.AccessToken = newTokens.AccessToken
		sess.RefreshToken = newTokens.RefreshToken
		sess.ExpiresAt = time.Now().Add(time.Duration(newTokens.ExpiresIn) * time.Second)
	}

	// Обновляем время последней активности
	s.sessionStore.RefreshActivity(ctx, sessionID)

	return sess, newCookie, nil
}

func (s *Service) Logout(ctx context.Context, sessionID string) error {
	// Получаем сессию для refresh token
	sess, err := s.sessionStore.Get(ctx, sessionID, true)
	if err != nil {
		return nil // Сессия уже не существует
	}

	// Пытаемся выполнить логаут в Keycloak
	if err := s.keycloakClient.Logout(ctx, sess.RefreshToken); err != nil {
		// Логируем ошибку, но все равно удаляем сессию
		fmt.Printf("Warning: keycloak logout failed: %v\n", err)
	}

	// Удаляем сессию
	return s.sessionStore.Delete(ctx, sessionID)
}

func (s *Service) GetSessionCookie(sessionID string) *http.Cookie {
	return &http.Cookie{
		Name:     s.sessionConfig.cookieName,
		Value:    sessionID,
		Domain:   s.sessionConfig.cookieDomain,
		Path:     "/",
		Secure:   s.sessionConfig.secure,
		HttpOnly: s.sessionConfig.httpOnly,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   s.sessionConfig.maxAge,
	}
}

func (s *Service) ClearSessionCookie() *http.Cookie {
	return &http.Cookie{
		Name:     s.sessionConfig.cookieName,
		Value:    "",
		Domain:   s.sessionConfig.cookieDomain,
		Path:     "/",
		Secure:   s.sessionConfig.secure,
		HttpOnly: s.sessionConfig.httpOnly,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Now().Add(-1 * time.Hour),
	}
}

func generateRandomString(size int) string {
	randomBytes := make([]byte, 32)
	_, err := rand.Read(randomBytes)
	if err != nil {
		panic(err)
	}
	return base32.StdEncoding.EncodeToString(randomBytes)[:size]
}
