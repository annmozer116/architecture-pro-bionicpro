# OTP
### Настройка в Keycloak (realm-export-final.json)

- **Required Action «Configure OTP»** (`CONFIGURE_TOTP`): включена, `defaultAction: true` — при первом входе (или при следующем, если ещё не настраивали) пользователь обязан пройти шаг настройки OTP.
- **Browser flow**: в flow **browser** используется подпот с формами: **Username Password Form (REQUIRED)** → **OTP Form (REQUIRED)**. То есть после ввода логина/пароля всегда запрашивается одноразовый код.


### Как тестировать OTP

1. **Первый вход под пользователем LDAP** (например, `john.doe` / `password`):
   - Keycloak после проверки пароля показывает экран **Configure OTP**.
   - Установите на телефон приложение **Google Authenticator** или **FreeOTP**.
   - Отсканируйте QR-код с экрана Keycloak (или введите секрет вручную).
   - Введите первый 6-значный код из приложения и подтвердите.
   - Дальше редирект на callback auth-service и выдача session_id.

2. **Последующие входы**:
   - Вводите логин и пароль.
   - На следующем шаге Keycloak показывает форму **OTP** — введите текущий 6-значный код из того же приложения (TOTP обновляется каждые 30 секунд).

Если OTP не настроен, Keycloak принудительно ведёт на Configure OTP; без ввода кода вход не завершится.

# LDAP

Группы и маппинг ролей:

- Группа **user**: `jane.smith`
- Группа **prothetic_user**: `john.doe`, `alex`

В Keycloak realm эти группы маппятся в одноимённые realm roles (см. `keycloak/realm-export-final.json` и `ldap/README.md`).

### Пользователи в realm export (Keycloak)

При импорте realm из `keycloak/realm-export-final.json` (или `realm-export.json`) создаётся конфигурация LDAP-провайдера; сами пользователи подтягиваются из LDAP при синхронизации. В Keycloak Admin:

1. **User federation** → **ldap** → **Sync all users** — подтянуть пользователей из LDAP.
2. **Sync LDAP Roles to Keycloak** — подтянуть роли (группы) в realm.

После синхронизации в списке пользователей появятся john.doe, jane.smith, alex с атрибутами и ролями из LDAP. Для входа испольузем **логин = uid** (например, `alex`) и пароль **password**.

# Yandex ID Identity Brokering

## Overview

Realm настороен для использования **Identity Brokering** с помощью **Yandex ID** в качестве внешнего Identity Provider. Пользователи могут аутентифицироваться с помощью Яндекс SSO; после аутентификации пользователь должен дать согласие на обработку данных; Keycloak умеет обращться к Яндексу за получением профиля пользвоателя и сохранять

## Keycloak конфигурация (realm-export-final.json)
- В **Identity providers** добавлен провайдер с alias **yandex** (тип OpenID Connect):
  - **Authorization URL**: `https://oauth.yandex.ru/authorize`
  - **Token URL**: `https://oauth.yandex.ru/token`
  - **User Info URL**: `https://login.yandex.ru/info`
- **Identity Provider Mappers** переносят данные из Yandex в атрибуты пользователя Keycloak: `id` → `yandex_id`, `login` → username, `default_email` → email, имя/фамилия и т.д.
- - **consentRequired**: `true` — пользователь должен дать согласие на хранение и обработку данных
- На странице входа Keycloak отображается кнопка входа через Yandex; после авторизации в Яндексе Keycloak получает код, обменивает его на токены и запрашивает профиль по User Info URL.
- **identityProviderMappers**: маппинг данных Яндекс профиля на Keycloak user:
  - `id` → `yandex_id`
  - `login` → username (template `${ALIAS}.${CLAIM.login}`)
  - `default_email` → `email`
  - `real_name.first_name` → `firstName`
  - `real_name.last_name` → `lastName`

### Что нужно сделать вручную

1. **Зарегистрировать приложение в Yandex OAuth**: [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new). Указать **Callback URI** Keycloak:  
   `http://localhost:8080/realms/reports-realm/broker/yandex/endpoint`  
   Включить нужные права (Yandex ID: login, email, user info).

2. **В Keycloak Admin** в настройках IdP **yandex** прописать выданные **Client ID** и **Client secret** (в realm export секреты не подставляются из env).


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
