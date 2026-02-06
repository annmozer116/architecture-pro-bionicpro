# Задание 1. Повышение безопасности системы

### Задача 1. Предложите архитектурное решение и доработайте диаграмму C4 
для управления учётными данными пользователя. 

- Добавлен микросервис аутентификации: интеграция с Keycloak, управление сессиями, поддержка LDAP, OTP и Yandex OAuth2.
- Подробное описание микросервиса ниже в статье, за исключением кэширования: в POC разработано хранение токенов в локальной памяти, но для production решения требуется перенести кэш в распределенную систему, например redis
- Точки обязательной аунтетификации: приложение для пользователя (внешний контур), CRM (внутренний контур)
- Для CRM Bitrix допустимо использовать прямую интеграцию с Keycloak (почти умеет из коробки) с помощью Code Grant+PKCE. Это не очень безопасно, но с учетом того, что CRM находится в защищенном контуре - допустимо для первой итерации защиты
- Для приложения пользователя требуется более продвинутая защита (внешний контур, легче доступ), поэтому весь флоу аутентифкации проходит через auth-service
- В качестве баз данных с пользователями к Keycloak подключены LDAP сервера разных представительств
- Для внутренних сотрудников обязательно использование MFA (для этого подключена опция в Keycloak)
- Для внешних пользователей есть потребность использовать внешние IDP, например Yandex SSO, Google SSO (на схеме представлен Yandex для примера)

![Архитектура аутентификации](diagrams/Task1-auth.drawio.png)

---
### Задача 2. Улучшите безопасность существующего приложения, заменив Code 
Grant на PKCE. 

Для PKCE флоу была использована готовая библиотека на frontend:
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

Для следующих заданий был разработан отдельный компонент, т.к. использовалась другая интеграция (оставлен закомментированным для истории).

Логика:
1. Отправляем SHA256(code_verifier) на /auth
![Отправляем SHA256(code_verifier) на /auth](Task1-screenshots/1-pkce-front.png)

2. Запрашиваем токен с указанием code_verifier
![Запрашиваем токен](Task1-screenshots/2-pkce-front.png)

### Задача 3. Обеспечьте безопасное получение и хранение access-и refresh-токенов.

Разработан **Auth-Service**: не отдаёт клиенту access/refresh токены напрямую, а выдаёт только **session_id** в cookie и сам обменивает code на токены, хранит refresh token и при необходимости обновляет access token.

Подробнее описано в [README.md](bionicpro-auth/README.md) auth-service

---
### Задача 4. Добавьте LDAP для возможности получения данных о пользователях представительства BionicPRO в другой стране.

Keycloak настроен на **User Federation** с LDAP (OpenLDAP в docker-compose). Пользователи и роли задаются в LDAP; Keycloak синхронизирует их в realm.

### Пользователи в LDAP (config.ldif)

Данные заданы в `ldap/config.ldif`:

| Логин (uid)    | Пароль   | Email            | Описание     |
|----------------|----------|------------------|--------------|
| **john.doe**   | password | john@example.com | John Doe     |
| **jane.smith** | password | jane@example.com | Jane Smith   |
| **alex**       | password | alex@example.com | Alex Johnson |

---

## Задача 5. Настройте MFA.

Включена двухфакторная аутентификация через **TOTP** (одноразовые коды из приложения типа Google Authenticator или FreeOTP).

### Скриншоты заданий 3-5

1. Авторизация под LDAP пользвоателем:
![Авторизация под LDAP пользвоателем](Task1-screenshots/1-ldap-user.png)

2. Ввод OTP:
![Ввод OTP](Task1-screenshots/2-ldap-user-otp.png)

3. Принятие согласия:
![Принятие согласия](Task1-screenshots/3-ldap-user-agreement.png)

4. Пользователь аутентифицирован (видим user_id, username)
![Пользователь аутентифицирован](Task1-screenshots/4-ldap-user-authed.png)

---

## Задача 6. Добавьте OAuth 2.0 от Яндекс ID.

В Keycloak настроен внешний IdP **Yandex ID** (OAuth2/OIDC): пользователи могут входить через аккаунт Яндекса.

### Что сделано в realm

- В **Identity providers** добавлен провайдер с alias **yandex** (тип OpenID Connect):
  - **Authorization URL**: `https://oauth.yandex.ru/authorize`
  - **Token URL**: `https://oauth.yandex.ru/token`
  - **User Info URL**: `https://login.yandex.ru/info`
- **Identity Provider Mappers** переносят данные из Yandex в атрибуты пользователя Keycloak: `id` → `yandex_id`, `login` → username, `default_email` → email, имя/фамилия и т.д.
- На странице входа Keycloak отображается кнопка входа через Yandex; после авторизации в Яндексе Keycloak получает код, обменивает его на токены и запрашивает профиль по User Info URL.

Скриншоты полного пути на примере Yandex SSO:
1. Долго не заходили, поэтому получаем 401 на /me
![401 me](Task1-screenshots/full-path-1.png)

2. Это заставляет сделать login через auth-service, который редиректит на Кейклок, потому что сесия не действительна уже
![login redirect to keycloak](Task1-screenshots/full-path-2.png)

3. Завершение аутентификации (пользователь уже аутентифицирован в яндексе)
- Видим переход на авторизационные эндпоинты Keycloak с возвратом на  /callback auth-service (через nginx front proxy)
- /callback завершает аутентификацию, создает сессию и редиректит на интерфейс
- видим данные пользователя из yandex
![Завершение аутентификации](Task1-screenshots/full-path-3.png)

4. Запрашиваем данные по /me и видим ротацию сессии
![Ротация](Task1-screenshots/full-path-4.png)

5. Проверим DB auth-service (схема auth)
![DB](Task1-screenshots/2-yandex-db.png)


