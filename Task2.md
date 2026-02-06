# Задание 2. Разработка сервиса отчётов

---

Пользователи хотят, чтобы у них была возможность получать данные о работе своего протеза и просматривать их в виде отчёта. 
Вам нужно написать отдельный сервис для отчётов. Он будет генерировать отчёты из данных, которые собираются из разных источников, — CRM и DB.

---
## Задача 1. Создать архитектуру решения для подготовки и получения отчётов.

Для получения отчетов предлагаю реализовать 2 этапа доработки системы:
- Day 1: 
    - регламентная загрузка витрины с помощью Airflow оркестратора подключением к БД телеметрии и CRM и загрузкой данных в OLTP базу
    - В Качестве OLTP предпочтительно использовать Clickhouse, но при отсутствии компетенций можно сделать MVP на PostgreSQL
    - API сервис телеметрии долежн быть интегрирован с сервисом аутентификации (см. арх в ![Task1.md](Task1.md))
- Day 2:
    - для снижения нагрузки на БД источники заменить регламентную загрузку на потоковое обновление с помощью CDC механизма Debezium + Kafka
    - для оптимизации запросов к OLTP базе реализовать кэширование через S3: при первичном запросе сохранять отчет в S3 и отдавать ссылку на nginx-aka-cdn для скачивания. При повторном запросе без изменения параметров (фильтры, пользователь) отдавать ссылку на уже готовый отчет в S3 без перегенерации
    - Ссылки на готовые отчеты можно хранить в Postgresql телеметрии

![Day1](diagrams/Task2-report-Day1.drawio.png)
![Day2](diagrams/Task2-report-Day2.drawio.png)


## Задача 2. Разработать Airflow DAG и настроить его на запуск по расписанию.

### Источники данных (схемы в PostgreSQL)

- **CRM** (схема `crm`): таблицы `customers` и `prostheses`. Извлекаются клиенты и их активные протезы (id, модель, даты установки/калибровки). SQL: `extract_crm.sql`.
- **Телеметрия** (схема `telemetry`): таблица `telemetry_raw_events`. Агрегация за последние 24 часа по дате и `prothesis_id_int`: количество событий, средние response_time_ms, signal_quality, battery_level, счётчики успешных/неуспешных действий, grab/release/point, медленные отклики, низкий заряд. SQL: `extract_telemetry.sql`.
- При инициации БД выполняются инициализирующие скрипты: postgres-main/init-scripts
- В том числе наполнение тестовыми данными для john@example.com, jane@example.com, alex@example.com

### OLAP (ClickHouse)

- **База:** `analytics`.
- **Таблица:** `customer_telemetry_mart` — витрина «клиент + протез + агрегированная телеметрия по дате». Создаётся скриптом `create_clickhouse_table.sql` (MergeTree, партиционирование по месяцу, TTL 3 месяца).

### Расписание

- **Schedule:** `0 2 * * *` — ежедневно в 02:00 (cron). DAG: `crm_telemetry_etl_sql_files`.

### Логика DAG (шаги)

1. **setup_clickhouse** — создание БД `analytics` и таблицы `customer_telemetry_mart` в ClickHouse (если нет).
2. **extract_crm** — извлечение данных CRM из PostgreSQL (customers + prostheses) через `extract_crm.sql`.
3. **extract_telemetry** — извлечение и агрегация телеметрии из `telemetry.telemetry_raw_events` через `extract_telemetry.sql`.
4. **merge_and_load** — объединение CRM и телеметрии по `prosthesis_id` (left join), приведение типов и дат, заполнение пропусков нулями; загрузка в `customer_telemetry_mart` (колонки витрины + `etl_batch_id`, `etl_processed_at`).
5. **validate_data** — проверка загрузки: количество записей, по дате запуска, уникальные клиенты/протезы, средние события, протезы с событиями.

Порядок: `setup_clickhouse` → параллельно `extract_crm` и `extract_telemetry` → `merge_and_load` → `validate_data`. Подключение к Postgres — через Airflow connection `crm_telemetry`, к ClickHouse — по хосту `clickhouse:8123`.

---

## Задача 3. Создайте бэкенд-часть приложения для API.
## Задача 4. Реализуйте ограничение доступа к эндпоинту отчётности.

- **Эндпоинт:** `GET /api/reports?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD`.
- **Авторизация:** запрос идёт через middleware: проверка cookie `session_id` в Auth-Service; из контекста берутся `user_id`, `username`, **email**.
- **Параметры:** обязательны `start_date` и `end_date` в формате YYYY-MM-DD; `end_date` ≥ `start_date`.
- **Логика:** по **email** пользователя (нормализованному, lowercase) выбираются из ClickHouse витрины `customer_telemetry_mart` только строки, где `customer_email` совпадает с email пользователя, и дата события (`event_date`) попадает в указанный диапазон.
- **Ответ:** JSON с полями `user_id`, `username`, `email`, `start_date`, `end_date`, массив `data` (строки витрины) и `count`. Таким образом, пользователь видит отчёт только по своим протезам (привязанным к его email в CRM/витрине).

Дополнительно: `GET /api/reports/file` с теми же параметрами возвращает ссылку на JSON-файл отчёта в S3 (CDN); при отсутствии файла он генерируется из витрины и сохраняется в MinIO. Подробнее — в **Task3.md**.

## Задача 5. Добавьте в UI кнопку получения отчёта и вызова эндпоинта его генерации.

Скриншоты:

1. Запрос данных по пользователю, у которого нет данных
![No data](Task2-screenshots/1-nodata.png)

2. Данные по пользователю alex (у него 1 протез)

![Alex data](Task2-screenshots/1-alexdata.png)

3. Данные по пользователю john.doe (у него 2 протеза)

![john data](Task2-screenshots/1-johndata.png)

