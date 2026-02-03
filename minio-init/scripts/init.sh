#!/bin/sh
set -e

# MinIO endpoint (host:port), root credentials, and app user to create
MINIO_ENDPOINT="${MINIO_ENDPOINT:-minio:9000}"
MINIO_ROOT_USER="${MINIO_ROOT_USER:-admin}"
MINIO_ROOT_PASSWORD="${MINIO_ROOT_PASSWORD:-admin}"
APP_USER="${APP_USER:-app_user}"
APP_SECRET="${APP_SECRET:-app_secret}"
ALIAS="${ALIAS:-myminio}"

echo "Waiting for MinIO at $MINIO_ENDPOINT..."
until mc alias set "$ALIAS" "http://$MINIO_ENDPOINT" "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" 2>/dev/null; do
  echo "MinIO not ready, retrying in 3s..."
  sleep 3
done
echo "MinIO is up."

# Create bucket if not exists
mc mb "$ALIAS/reports" --ignore-existing
echo "Bucket reports ready."

# Apply bucket policy: public read for reports (so CDN can serve without auth)
mc anonymous set download "$ALIAS/reports"
echo "Bucket policy set (public read)."

# Create IAM policy for app user (read/write reports only)
mc admin policy create "$ALIAS" reports-rw /policies/reports-rw.json 2>/dev/null || true
echo "Policy reports-rw ready."

# Create app user with access key = APP_USER, secret key = APP_SECRET
if mc admin user list "$ALIAS" 2>/dev/null | grep -q "^${APP_USER}$"; then
  echo "User $APP_USER already exists."
else
  mc admin user add "$ALIAS" "$APP_USER" "$APP_SECRET"
  echo "User $APP_USER created."
fi

# Attach policy to app user
mc admin policy attach "$ALIAS" reports-rw --user "$APP_USER"
echo "Policy attached to $APP_USER."

echo "MinIO init done."
