# bionicpro-auth

Микросервис аутентификации на Go: интеграция с Keycloak по флоу Authorization Code + PKCE, обмен кода на токены, хранение сессий с зашифрованным refresh token и валидация сессии по cookie `session_id` для других сервисов (например, report-service).

## Структура проекта

- `cmd/bionicpro-auth` — точка входа, HTTP-сервер
- `internal/config` — конфигурация из переменных окружения
- `internal/auth` — бизнес-логика и HTTP-обработчики (login, callback, validate, logout, me)
- `internal/keycloak` — клиент Keycloak (обмен code на токены, refresh, userinfo)
- `internal/session` — хранилище сессий (in-memory), шифрование refresh token, ротация
- `internal/crypto` — AES-GCM шифрование
- `internal/profile` — опциональное сохранение профилей пользователей (Postgres)

## Конфигурация

Чтение настроек из переменных окружения:

| Переменная               | Описание                                        | По умолчанию                              |
|--------------------------|-------------------------------------------------|-------------------------------------------|
| `PORT`                   | Порт HTTP-сервера                               | `8081`                                    |
| `KEYCLOAK_URL`           | URL Keycloak                                    | `http://localhost:8080`                   |
| `KEYCLOAK_REALM`         | Имя realm                                       | `myrealm`                                 |
| `KEYCLOAK_CLIENT_ID`     | ID клиента Keycloak                             | `myclient`                                |
| `KEYCLOAK_CLIENT_SECRET` | Секрет клиента                                  | — (обязательно)                           |
| `ENCRYPTION_KEY`         | Ключ для шифрования refresh token (AES)         | — (обязательно)                           |
| `SESSION_MAX_AGE`        | Макс. время жизни сессии, сек                   | `7200` (2 ч)                              |
| `SESSION_IDLE_TIMEOUT`   | Таймаут неактивности (например `10m`)           | `10m`                                     |
| `SESSION_COOKIE_NAME`    | Имя cookie с session_id                         | `session_id`                              |
| `SESSION_COOKIE_DOMAIN`  | Домен cookie                                    | пусто                                     |
| `SESSION_SECURE`         | Cookie только по HTTPS                          | `false`                                   |
| `SESSION_HTTP_ONLY`      | HttpOnly для cookie                             | `true`                                    |
| `AUTH_REDIRECT_URI`      | Callback URL после входа в Keycloak             | `http://localhost:3000/api/auth/callback` |
| `PROFILE_DSN`            | DSN Postgres для таблицы профилей (опционально) | —                                         |
| `FRONTEND_ORIGIN`        | Origin фронтенда для CORS                       | `http://localhost:3000`                   |

## API (эндпоинты)

| Метод     | Путь            | Описание                                                                                                                                                                                        |
|-----------|-----------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| GET, POST | `/api/login`    | Инициирует вход: возвращает URL редиректа в Keycloak (state, PKCE). Фронт редиректит пользователя по этому URL.                                                                                 |
| GET       | `/api/callback` | Callback от Keycloak: принимает `code` и `state`, обменивает code на токены, создаёт сессию, выставляет cookie `session_id` и редиректит в приложение.                                          |
| GET       | `/api/validate` | Валидация сессии для бизнес-сервисов. Cookie: `session_id`. Ответ: JSON с `valid`, `user_id`, `username`, `email` и т.д. При ротации сессии возвращает заголовок Set-Cookie с новым session_id. |
| GET       | `/api/me`       | Информация о текущем пользователе (требует cookie `session_id`).                                                                                                                                |
| POST      | `/api/logout`   | Выход: инвалидация сессии в Keycloak и удаление сессии, сброс cookie.                                                                                                                           |
| GET       | `/health`       | Проверка живости сервиса.                                                                                                                                                                       |


## Интеграция с Keycloak

- Вход через **Authorization Code + PKCE**: фронтенд запрашивает у auth-service URL для редиректа в Keycloak; после логина Keycloak возвращает `code` на callback auth-service.
- Auth-service обменивает `code` + `code_verifier` на **access_token** и **refresh_token** в Keycloak.
- Токены не отдаются клиенту: клиент получает только cookie **session_id**, по которому auth-service в своей памяти находит сессию с токенами.

## Хранение refresh token в зашифрованном виде

- В хранилище сессий (in-memory) сохраняется только зашифрованный refresh token (AES, ключ задаётся через `ENCRYPTION_KEY`).
- Access token хранится в открытом виде (нужен для проверки и для запросов к Keycloak/API); при чтении сессии refresh token расшифровывается только когда нужен refresh.
- Так снижается риск утечки refresh token при дампе памяти или логировании.

## Возврат session_id и ротация

- В ответ на успешный callback auth-service выставляет cookie **session_id** (имя задаётся `SESSION_COOKIE_NAME`, по умолчанию `session_id`) и редиректит пользователя в приложение.
- При каждом вызове **ValidateSession** (например, со стороны report-service) auth-service может выполнить **ротацию сессии**: создать новую сессию, перенести в неё данные, удалить старую и вернуть в ответе **Set-Cookie** с новым session_id. Бизнес-сервисы (report-service) обязаны пробрасывать этот Set-Cookie клиенту, чтобы браузер получил обновлённый session_id.

## Таймауты: access token, refresh token, session_max_age, session_idle_timeout

| Параметр          | Переменная    | По умолчанию                                                   | Логика                                                                                                                                                                       |
|-------------------|---------------|----------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Access token**  | (из Keycloak) | задаётся в Keycloak (установлен 5 мин)                         | Срок жизни JWT access token. При валидации сессии auth-service проверяет, не истёк ли access token; если истёк — использует refresh token и обновляет пару токенов в сессии. |
| **Refresh token** | (из Keycloak) | задаётся в Keycloak (установлен 30 минут для удобства отладки) | Срок жизни refresh token. Если при обновлении Keycloak вернёт ошибку (в т.ч. истёк refresh) — сессия удаляется, клиент получает 401.                                         |
| **session_max_age**      | `SESSION_MAX_AGE`      | 7200 (2 часа)                           | **Максимальное время жизни сессии** с момента создания (`CreatedAt`). Если прошло больше этого времени (в секундах) — сессия считается просроченной и удаляется. При ротации время выпуска сессии не меняется.
| **session_idle_timeout** | `SESSION_IDLE_TIMEOUT` | 7200 (2 часа)                          | **Таймаут неактивности**. При каждом успешном ValidateSession обновляется `LastActivity`. Если с момента последней активности прошло больше этого интервала — сессия удаляется. |

Итог: сессия считается валидной только если не истекла по **max_age**, не истекла по **idle_timeout**, и при истёкшем access token успешно выполняется refresh.


## Запуск локально

```bash
cd bionicpro-auth
go run ./cmd/bionicpro-auth
```

Необходимо задать переменные окружения (или использовать `.env`): как минимум `KEYCLOAK_CLIENT_SECRET` и `ENCRYPTION_KEY`.

Пример через docker-compose см. в корневом `docker-compose.yaml` (сервис `auth-service`).
