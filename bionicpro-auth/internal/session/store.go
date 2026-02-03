package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/crypto"
)

type Session struct {
	ID                    string    `json:"id"`
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	UserID                string    `json:"user_id"`
	Username              string    `json:"username"`
	Email                 string    `json:"email"` // for report-service: filter mart by customer_email
	CreatedAt             time.Time `json:"created_at"`
	LastActivity          time.Time `json:"last_activity"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
	ExpiresAt             time.Time `json:"expires_at"` // session max lifetime (CreatedAt + SessionMaxTTL)
}

type State struct {
	State     string
	ReturnURL string
	ExpiresAt time.Time
}

type Store interface {
	Create(ctx context.Context, accessToken, refreshToken, userID, username, email string, expiresIn int) (*Session, error)
	Get(ctx context.Context, sessionID string, decrypt bool) (*Session, error)
	UpdateTokens(ctx context.Context, sessionID, accessToken, refreshToken string, expiresIn int) error
	Delete(ctx context.Context, sessionID string) error
	RefreshActivity(ctx context.Context, sessionID string) error
	Rotate(ctx context.Context, oldSessionID string) (*Session, error)
	SaveState(state string, returnURL string, duration time.Duration)
	GetReturnURL(state string) (string, error)
	DeleteState(state string)
}

type InMemoryStore struct {
	encryptor crypto.Encryptor
	sessions  map[string]*Session
	states    map[string]*State
	mu        sync.RWMutex
	config    struct {
		sessionMaxTTL  time.Duration // session expires if time.Since(CreatedAt) > this
		sessionIdleTTL time.Duration // session expires if time.Since(LastActivity) > this
	}
}

func NewInMemoryStore(encryptor crypto.Encryptor, sessionMaxTTL, sessionIdleTTL time.Duration) *InMemoryStore {
	store := &InMemoryStore{
		sessions:  make(map[string]*Session),
		states:    make(map[string]*State),
		encryptor: encryptor,
	}
	store.config.sessionMaxTTL = sessionMaxTTL
	store.config.sessionIdleTTL = sessionIdleTTL
	return store
}

func (s *InMemoryStore) SaveState(state string, returnURL string, duration time.Duration) {
	now := time.Now()
	expiresAt := now.Add(duration * time.Second)
	stateObj := &State{
		State:     state,
		ReturnURL: returnURL,
		ExpiresAt: expiresAt,
	}
	s.mu.Lock()
	s.states[state] = stateObj
	s.mu.Unlock()
}

func (s *InMemoryStore) GetReturnURL(state string) (string, error) {
	s.mu.RLock()
	stateObj, exists := s.states[state]
	s.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("session not found")
	}

	if time.Since(stateObj.ExpiresAt) > 0 {
		s.DeleteState(state)
		return "", fmt.Errorf("session expired")
	}

	return stateObj.ReturnURL, nil
}

func (s *InMemoryStore) DeleteState(state string) {
	s.mu.Lock()
	delete(s.states, state)
	s.mu.Unlock()
}

// jwtExp decodes JWT payload (no verify) and returns exp claim as time.Time. Returns zero time on error.
func jwtExp(token string) time.Time {
	parts := strings.SplitN(token, ".", 3)
	if len(parts) != 3 {
		return time.Time{}
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}
	}
	var claims struct {
		Exp float64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return time.Time{}
	}
	if claims.Exp == 0 {
		return time.Time{}
	}
	return time.Unix(int64(claims.Exp), 0)
}

func (s *InMemoryStore) Create(ctx context.Context, accessToken, refreshToken, userID, username, email string, expiresIn int) (*Session, error) {
	sessionId, err := generateSessionID()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	accessTokenExpiresAt := jwtExp(accessToken)
	if accessTokenExpiresAt.IsZero() {
		accessTokenExpiresAt = now.Add(time.Duration(expiresIn) * time.Second)
	}
	refreshTokenExpiresAt := jwtExp(refreshToken)
	if refreshTokenExpiresAt.IsZero() {
		refreshTokenExpiresAt = now.Add(30 * 24 * time.Hour) // default 30 days if not JWT
	}
	sessionExpiresAt := now.Add(s.config.sessionMaxTTL)

	encryptedRT, err := s.encryptor.Encrypt(refreshToken)
	if err != nil {
		return nil, err
	}

	log.Printf("Session created with dates: accessTokenExpiresAt= %s, refreshTokenExpiresAt=%s, sessionExpiresAt=%s ",
		accessTokenExpiresAt.Local().String(),
		refreshTokenExpiresAt.Local().String(),
		sessionExpiresAt.Local().String(),
	)

	session := &Session{
		ID:                    sessionId,
		AccessToken:           accessToken,
		RefreshToken:          encryptedRT,
		UserID:                userID,
		Username:              username,
		Email:                 email,
		CreatedAt:             now,
		LastActivity:          now,
		AccessTokenExpiresAt:  accessTokenExpiresAt,
		RefreshTokenExpiresAt: refreshTokenExpiresAt,
		ExpiresAt:             sessionExpiresAt,
	}

	s.mu.Lock()
	s.sessions[sessionId] = session
	s.mu.Unlock()

	return session, nil
}

func (s *InMemoryStore) Get(ctx context.Context, sessionID string, decrypt bool) (*Session, error) {
	s.mu.RLock()
	session, exists := s.sessions[sessionID]
	s.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session not found")
	}

	now := time.Now()
	if now.Sub(session.CreatedAt) > s.config.sessionMaxTTL {
		s.Delete(ctx, sessionID)
		return nil, fmt.Errorf("session expired by max ttl ")
	}
	if now.Sub(session.LastActivity) > s.config.sessionIdleTTL {
		s.Delete(ctx, sessionID)
		return nil, fmt.Errorf("session expired by idle ttl")
	}

	sess := &Session{
		ID:                    session.ID,
		AccessToken:           session.AccessToken,
		UserID:                session.UserID,
		Username:              session.Username,
		Email:                 session.Email,
		CreatedAt:             session.CreatedAt,
		LastActivity:          session.LastActivity,
		AccessTokenExpiresAt:  session.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: session.RefreshTokenExpiresAt,
		ExpiresAt:             session.ExpiresAt,
	}

	if decrypt {
		decryptedRT, err := s.encryptor.Decrypt(session.RefreshToken)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt refresh token: %w", err)
		}
		sess.RefreshToken = decryptedRT
	} else {
		sess.RefreshToken = session.RefreshToken
	}

	return sess, nil
}

func (s *InMemoryStore) UpdateTokens(ctx context.Context, sessionID, accessToken, refreshToken string, expiresIn int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return fmt.Errorf("session not found")
	}

	now := time.Now()
	accessTokenExpiresAt := jwtExp(accessToken)
	if accessTokenExpiresAt.IsZero() {
		accessTokenExpiresAt = now.Add(time.Duration(expiresIn) * time.Second)
	}
	refreshTokenExpiresAt := jwtExp(refreshToken)
	if refreshTokenExpiresAt.IsZero() {
		refreshTokenExpiresAt = now.Add(30 * 24 * time.Hour)
	}

	encryptedRT, err := s.encryptor.Encrypt(refreshToken)
	if err != nil {
		return err
	}

	session.AccessToken = accessToken
	session.RefreshToken = encryptedRT
	session.AccessTokenExpiresAt = accessTokenExpiresAt
	session.RefreshTokenExpiresAt = refreshTokenExpiresAt
	session.LastActivity = now

	log.Printf("Tokens Updated")

	return nil
}

func (s *InMemoryStore) Delete(ctx context.Context, sessionID string) error {
	s.mu.Lock()
	delete(s.sessions, sessionID)
	s.mu.Unlock()
	return nil
}

func (s *InMemoryStore) RefreshActivity(ctx context.Context, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return fmt.Errorf("session not found")
	}

	session.LastActivity = time.Now()
	return nil
}

// Rotate создает новую сессию на основе старой и удаляет старую
func (s *InMemoryStore) Rotate(ctx context.Context, oldSessionID string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Получаем старую сессию
	oldSession, exists := s.sessions[oldSessionID]
	if !exists {
		return nil, fmt.Errorf("old session not found")
	}

	// 3. Создаем новую сессию с теми же данными
	newSessionID, err := generateSessionID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate new session id: %w", err)
	}

	now := time.Now()
	newSession := &Session{
		ID:                    newSessionID,
		AccessToken:           oldSession.AccessToken,
		RefreshToken:          oldSession.RefreshToken,
		UserID:                oldSession.UserID,
		Username:              oldSession.Username,
		Email:                 oldSession.Email,
		CreatedAt:             now,
		LastActivity:          now,
		AccessTokenExpiresAt:  oldSession.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: oldSession.RefreshTokenExpiresAt,
		ExpiresAt:             now.Add(s.config.sessionMaxTTL),
	}

	// 5. Atomic swap: создаем новую сессию ДО удаления старой
	s.sessions[newSessionID] = newSession

	// 6. Удаляем старую сессию (но не сразу для grace period)
	go s.delayedDelete(oldSessionID, 1*time.Second)

	// 7. Логируем ротацию
	log.Printf("Session rotated: %s -> %s for user %s, expires at %s",
		oldSessionID, newSessionID, oldSession.Username, newSession.ExpiresAt.Local().String())

	return newSession, nil
}

// Вспомогательный метод для отложенного удаления
func (s *InMemoryStore) delayedDelete(sessionID string, delay time.Duration) {
	time.Sleep(delay)
	s.mu.Lock()
	delete(s.sessions, sessionID)
	s.mu.Unlock()
}

func generateSessionID() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (s *InMemoryStore) cleanupWorker() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for id, session := range s.sessions {
			if now.Sub(session.CreatedAt) > s.config.sessionMaxTTL || now.Sub(session.LastActivity) > s.config.sessionIdleTTL {
				delete(s.sessions, id)
			}
		}
		s.mu.Unlock()
	}
}
