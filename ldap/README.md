# OpenLDAP для BionicPRO

## Развёртывание

OpenLDAP поднимается через Docker Compose (корневой `docker-compose.yaml`). При первом запуске сервис загружает конфигурацию из каталога `ldap/` (файл `config.ldif` монтируется в контейнер).

- **Base DN:** `dc=example,dc=com`
- **Admin DN:** `cn=admin,dc=example,dc=com`
- **Пароль администратора:** задаётся переменной `LDAP_ADMIN_PASSWORD` в `.env` (по умолчанию `admin`). Keycloak использует тот же пароль для подключения к LDAP; при смене пароля обновите настройки User Federation в Keycloak (realm **reports-realm** → User federation → ldap → Settings → Bind credential).

## Пользователи и роли (config.ldif)

- **People** (`ou=People,dc=example,dc=com`): пользователи `john.doe`, `jane.smith`, `alex` (пароль: `password`).
- **Groups** (`ou=Groups,dc=example,dc=com`): группы `user`, `prothetic_user` — маппятся на роли realm в Keycloak для офисов BionicPRO.

Соответствие групп LDAP и ролей Keycloak:

| Группа LDAP (cn) | Роль в Keycloak (realm) |
|------------------|-------------------------|
| user             | user                    |
| prothetic_user   | prothetic_user          |

## Интеграция с Keycloak

В Keycloak (файл `keycloak/realm-export.json`) настроена User Federation с этим LDAP-сервером и синхронизация ролей из групп LDAP. После импорта realm можно выполнить **Sync all users** и **Sync LDAP Roles to Keycloak** в Keycloak Admin (User federation → ldap), чтобы подтянуть пользователей и роли.

Если при импорте realm провайдер LDAP не создался (например, из‑за `parentId`), добавьте его вручную:

1. Realm **reports-realm** → User federation → Add provider → **ldap**.
2. Vendor: **Other**, Connection URL: `ldap://openldap:389`, Bind DN: `cn=admin,dc=example,dc=com`, Bind credential: значение `LDAP_ADMIN_PASSWORD` (например, admin).
3. Users DN: `ou=People,dc=example,dc=com`, RDN: `uid`, UUID: `uid`, User object classes: `inetOrgPerson, top`.
4. В настройках провайдера ldap → Mappers → создать маппер **role-ldap-mapper**: Roles DN `ou=Groups,dc=example,dc=com`, Role name LDAP attribute `cn`, Mode **LDAP_ONLY**.
