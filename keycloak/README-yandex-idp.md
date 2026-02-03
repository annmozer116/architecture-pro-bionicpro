# Yandex ID Identity Brokering

## Overview

The realm is configured for **Identity Brokering** with **Yandex ID** as an external Identity Provider. Users can sign in with Yandex; after authentication they are asked for **consent** to use their data; profile data from Yandex is requested by Keycloak and stored (in Keycloak and optionally in your application DB).

## Keycloak configuration (realm-export.json)

- **identityProviders**: Yandex IdP (OIDC) with:
  - Authorization: `https://oauth.yandex.ru/authorize`
  - Token: `https://oauth.yandex.ru/token`
  - User info: `https://login.yandex.ru/info`
- **consentRequired**: `true` — user is asked for permission to use data after login.
- **identityProviderMappers**: map Yandex profile into Keycloak user:
  - `id` → `yandex_id`
  - `login` → username (template `${ALIAS}.${CLAIM.login}`)
  - `default_email` → `email`
  - `real_name.first_name` → `firstName`
  - `real_name.last_name` → `lastName`

## Setup

### 1. Register an app in Yandex OAuth

1. Go to [Yandex OAuth – Register app](https://oauth.yandex.com/client/new).
2. Create an app (e.g. “BionicPRO Reports”).
3. Set **Callback URI** to Keycloak broker callback, e.g.:
   - `http://localhost:8080/realms/reports-realm/broker/yandex/endpoint`
   - For production use your Keycloak base URL.
4. Under **Permissions**, enable at least:
   - **Yandex ID** → access to login, email, and user info (e.g. `login:email`, `login:info`, or the scopes your app needs).
5. Save **Client ID** and **Client secret**.

### 2. Configure Yandex IdP in Keycloak

Because the realm JSON cannot use environment variables for secrets:

1. Open Keycloak Admin: **reports-realm** → **Identity providers** → **yandex** (or add provider **OpenID Connect v1.0** with alias `yandex`).
2. Set **Client ID** and **Client secret** from step 1.
3. Ensure:
   - **Authorization URL**: `https://oauth.yandex.ru/authorize`
   - **Token URL**: `https://oauth.yandex.ru/token`
   - **User Info URL**: `https://login.yandex.ru/info`
   - **Default scope**: e.g. `login:email login:info` (or as required by your Yandex app).
4. Save.

If you import the realm from scratch, create the Yandex provider and paste the same URLs and credentials.

### 3. Consent

With **Consent required** enabled in the realm, the first time a user logs in (or when consent is requested), Keycloak shows a consent screen so the user can allow the application to use their data.

### 4. Profile data

- **Keycloak**: Requests user info from Yandex (userinfo endpoint) and stores the user and mapped attributes (see mappers above). Brokered users appear in **Users** with attributes such as `yandex_id`, `email`, `firstName`, `lastName`.
- **Your service**: To store Yandex profile in your own database, after login get the user profile from Keycloak (e.g. token claims or Keycloak Userinfo / Admin API) and persist it. Example schema and integration options are in `../postgres-main/init-scripts/` (e.g. `user_profiles` table) and can be used by the auth or report service.

## Flow

1. User clicks “Yandex” on the Keycloak login page.
2. Keycloak redirects to Yandex ID.
3. User signs in and authorizes the app in Yandex.
4. Yandex redirects back to Keycloak with an authorization code.
5. Keycloak exchanges the code for tokens and calls `https://login.yandex.ru/info` to get profile data.
6. Keycloak creates/updates the user and applies mappers (Yandex ID, email, first/last name).
7. If consent is required, Keycloak shows the consent screen; user approves use of data.
8. User is logged in; the application receives tokens and can read user attributes (and optionally persist them in its DB).
