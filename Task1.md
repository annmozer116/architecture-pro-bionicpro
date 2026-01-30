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



