# Переразвёртывание Postgres с повторным выполнением init-скриптов

Скрипты из каталога `init-scripts/` выполняются **только при первом запуске** Postgres, когда каталог данных пустой. Чтобы применить обновлённые init-скрипты и заново создать схемы и данные:

## Вариант 1: Полный сброс (рекомендуется)

```bash
# Из корня проекта (где лежит docker-compose.yaml)

# 1. Остановить Postgres
docker compose stop postgres-main

# 2. Удалить контейнер (по желанию, для чистого старта)
docker compose rm -f postgres-main

# 3. Удалить каталог данных — при следующем запуске выполнятся все init-скрипты
rm -rf postgres-main/data

# 4. Запустить Postgres снова
docker compose up -d postgres-main
```

Скрипты выполняются по порядку: `01_init_schemas.sql` → `02_crm_schema.sql` → `03_telemetry_schema.sql` → `04_sample_data.sql` → `05_user_profiles.sql`.

## Вариант 2: Одной командой

```bash
docker compose stop postgres-main && rm -rf postgres-main/data && docker compose up -d postgres-main
```

## Важно

- **Потеря данных:** все данные в БД `postgres` (CRM, телеметрия, user_profiles и т.д.) будут пересозданы из init-скриптов.
- **Остальные сервисы:** если `auth-service` или другие сервисы используют этот Postgres, после поднятия БД их может потребоваться перезапустить.
- **pgAdmin:** существующие подключения и серверы в pgAdmin останутся рабочими; меняется только содержимое БД.
