package profile

import (
	"context"
	"encoding/json"
	"time"
)

// Profile holds user profile data from IdP (e.g. Yandex ID) for storage.
type Profile struct {
	UserID    string
	Username  string
	Email     string
	FirstName string
	LastName  string
	Source    string            // "yandex", "keycloak", "ldap"
	YandexID  string            // set when source is yandex
	RawAttrs  map[string]string // optional raw IdP attributes
	UpdatedAt time.Time
}

// Store persists user profiles (e.g. to auth.user_profiles in postgres).
type Store interface {
	Save(ctx context.Context, p *Profile) error
}

// NoopStore does nothing (when profile DB is not configured).
type NoopStore struct{}

func (NoopStore) Save(ctx context.Context, p *Profile) error { return nil }

// ProfileFromUserInfo builds a Profile from Keycloak UserInfo (which may come from Yandex IdP).
func ProfileFromUserInfo(userID, username, email, givenName, familyName, source string, rawAttrs map[string]string) *Profile {
	p := &Profile{
		UserID:    userID,
		Username:  username,
		Email:     email,
		FirstName: givenName,
		LastName:  familyName,
		Source:    source,
		UpdatedAt: time.Now(),
	}
	if rawAttrs != nil {
		p.RawAttrs = rawAttrs
		if id, ok := rawAttrs["yandex_id"]; ok {
			p.YandexID = id
		}
	}
	return p
}

// RawAttrsJSON returns RawAttrs as JSON for DB column raw_attributes.
func (p *Profile) RawAttrsJSON() ([]byte, error) {
	if len(p.RawAttrs) == 0 {
		return nil, nil
	}
	return json.Marshal(p.RawAttrs)
}
