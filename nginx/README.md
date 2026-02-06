# Nginx: обратный прокси и кэш для MinIO (CDN)

Nginx отдаёт объекты из MinIO с кэшированием статики, имитируя CDN для отчётов.

## Ошибка «Access Denied» (403) при скачивании

По умолчанию bucket’ы MinIO **приватные**. Запросы через Nginx идут без учётных данных, поэтому MinIO возвращает **Access Denied**, если для bucket’а не разрешено публичное чтение.

**Что сделать:** разрешить публичное чтение для bucket’а, с которого раздаётся CDN.

### В веб-консоли MinIO (http://localhost:9001)

1. Войти (admin / ваш `MINIO_ROOT_PASSWORD`).
2. **Buckets** → выбрать bucket (например, `reports`).
3. **Access** или **Manage** → **Access Rules** / **Anonymous**.
4. Либо выставить **Access** в **public** (только чтение), либо добавить **custom policy** с разрешением `s3:GetObject` для всех.

### Вариант: отдельная политика для bucket `reports`

Можно использовать политику, разрешающую анонимный `GetObject` только для этого bucket. Пример — в файле `minio-bucket-public-read-policy.json` (при необходимости замените имя bucket). В консоли MinIO: Bucket → **Access** → **Add policy** / **Edit policy** и вставьте JSON.

После включения публичного чтения для bucket запросы вида `http://localhost:8083/reports/2-yandex-db.png` будут выполняться без авторизации.

## Адреса

| Назначение           | URL                      | Порт |
|----------------------|--------------------------|------|
| CDN (кэш)            | http://localhost:8083    | 8083 |
| MinIO API напрямую   | http://localhost:9002    | 9002 |
| MinIO Console        | http://localhost:9001    | 9001 |

## Использование

- **С хоста:** для GET/HEAD по объектам использовать `http://localhost:8083`. Путь в формате: `http://localhost:8083/<bucket>/<key>`.
- **Из других контейнеров:** использовать хост `http://nginx-minio-cdn` (порт 80).

## Кэширование

- Кэшируются запросы GET и HEAD по `$request_uri`.
- Ответы 200/301/302/304 кэшируются на 1 день, 404 — на 1 минуту.
- Кэш хранится в volume `nginx_minio_cache` (макс. 2G, неактивные данные 7 дней).
- В заголовке ответа `X-Cache-Status`: `HIT`, `MISS`, `EXPIRED` и т.п.

## Конфигурация

- `conf.d/minio-cdn.conf` — конфиг reverse proxy и кэша.
- Каталог `./nginx/conf.d` монтируется в `/etc/nginx/conf.d`, в результате этот server блок используется как основной.
