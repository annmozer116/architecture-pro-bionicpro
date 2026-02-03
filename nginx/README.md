# Nginx MinIO CDN reverse proxy

Serves MinIO through Nginx with static file caching to emulate a CDN.

## Access Denied (403) when downloading

MinIO buckets are **private by default**. Requests through Nginx do not send credentials, so MinIO returns **Access Denied** unless the bucket allows anonymous read.

**Fix:** allow public read for the bucket used by the CDN.

### In MinIO Web Console (http://localhost:9001)

1. Log in (admin / your MINIO_ROOT_PASSWORD).
2. Open **Buckets** → select the bucket (e.g. `reports`).
3. Go to **Access** or **Manage** → **Access Rules** / **Anonymous**.
4. Either:
   - Set **Access** to **public** (read-only), or  
   - Add a **custom policy** that allows `s3:GetObject` for everyone.

### Optional: custom policy for bucket `reports`

Use a policy that allows anonymous `GetObject` only for that bucket. Example is in `minio-bucket-public-read-policy.json` (replace `reports` with your bucket name if needed). In MinIO Console: Bucket → **Access** → **Add policy** / **Edit policy** and paste the JSON.

After the bucket is public for read, `http://localhost:8083/reports/2-yandex-db.png` will work without login.

## Endpoints

| Use case | URL | Port |
|----------|-----|------|
| **CDN (cached)** | `http://localhost:8083` | 8083 |
| MinIO API direct | `http://localhost:9002` | 9002 |
| MinIO Console | `http://localhost:9001` | 9001 |

## Usage

- **From host:** use `http://localhost:8083` for object GET/HEAD. Path-style: `http://localhost:8083/<bucket>/<key>`.
- **From other containers:** use `http://nginx-minio-cdn` (port 80).

## Caching

- GET and HEAD are cached by `$request_uri`.
- 200/301/302/304 cached 1 day; 404 cached 1 minute.
- Cache stored in volume `nginx_minio_cache` (max 2G, 7d inactive).
- Response header `X-Cache-Status`: `HIT`, `MISS`, `EXPIRED`, etc.

## Config

- `conf.d/minio-cdn.conf` — reverse proxy and cache config.
- Mount `./nginx/conf.d` over `/etc/nginx/conf.d` so this is the only server.
