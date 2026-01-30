# Задание 1. Повышение безопасности системы

### Задача 1. Предложите архитектурное решение и доработайте диаграмму C4 для управления учётными данными пользователя. 


### Задача 2. Улучшите безопасность существующего приложения, заменив Code Grant на PKCE. 
Для PKCE флоу была использована готовая библиотека:
```
<ReactKeycloakProvider
      authClient={keycloak}
      initOptions={{
        onLoad: 'login-required', // или 'check-sso'
        pkceMethod: 'S256', // Включаем PKCE
        checkLoginIframe: false,
      }} >
```

- client_id: reports-frontend

1. Frontend → /api/login → Auth Service
2. Auth Service генерирует PKCE → возвращает auth_url
3. Frontend редиректит на Keycloak (auth_url)
4. Пользователь логинится в Keycloak
5. Keycloak редиректит на callback URL с code
6. Auth Service обменивает code + code_verifier на токены
7. Создается сессия, возвращается cookie

Task OTP
1. Required action: Configure OTP
requiredActions (new):
CONFIGURE_TOTP – enabled, defaultAction: true, priority 10
Effect: every user (new and existing at next login) must complete “Configure OTP” and set up TOTP (e.g. Google Authenticator or FreeOTP).

2. Browser flow with mandatory OTP
browserFlow: "browser" (explicit browser flow).
authenticationFlows (new):
Top-level flow browser: Cookie (ALTERNATIVE), SPNEGO (DISABLED), Identity Provider Redirector (ALTERNATIVE), subflow forms (ALTERNATIVE).
Subflow forms: Username Password Form (REQUIRED) → OTP Form (REQUIRED).
So after username/password, the user must always enter a one-time password from Google Authenticator or FreeOTP (TOTP).

Flow in practice
User opens login → username/password.
If OTP is not configured → Keycloak shows “Configure OTP” (scan QR with Google Authenticator/FreeOTP, enter code).
On every later login → after password, Keycloak shows OTP form; user enters the 6-digit code from the app.