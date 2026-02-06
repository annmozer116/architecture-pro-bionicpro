-- User profiles from Identity Brokering (e.g. Yandex ID).
-- The prosthetic/auth service persists profile data here after login.
CREATE TABLE IF NOT EXISTS auth.user_profiles (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         TEXT NOT NULL UNIQUE,   -- Keycloak sub
    username        TEXT NOT NULL,
    email           TEXT,
    first_name      TEXT,
    last_name       TEXT,
    yandex_id       TEXT,                  -- Yandex user id from IdP
    source          TEXT DEFAULT 'keycloak', -- 'yandex', 'keycloak', 'ldap'
    raw_attributes  JSONB,                -- full profile from IdP if needed
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

GRANT SELECT, INSERT, UPDATE ON auth.user_profiles TO app_user;

CREATE INDEX IF NOT EXISTS idx_user_profiles_user_id ON auth.user_profiles(user_id);
CREATE INDEX IF NOT EXISTS idx_user_profiles_yandex_id ON auth.user_profiles(yandex_id);

COMMENT ON TABLE auth.user_profiles IS 'User profile data from Keycloak/IdP (e.g. Yandex ID); filled by auth or report service after login';
