# Redeploy Postgres with fresh init scripts

Postgres runs scripts in `init-scripts/` **only on first startup** when the data directory is empty. To apply new init scripts and remove old schemas/data:

## Option 1: Full reset (recommended)

```bash
# From project root (where docker-compose.yaml is)

# 1. Stop Postgres
docker compose stop postgres-main

# 2. Remove the container (optional, ensures clean start)
docker compose rm -f postgres-main

# 3. Delete the data directory so init scripts run again
rm -rf postgres-main/data

# 4. Start Postgres again — it will see empty data and run all init-scripts in order
docker compose up -d postgres-main
```

Init scripts run in order: `01_init_schemas.sql` → `02_crm_schema.sql` → `03_telemetry_schema.sql` → `04_sample_data.sql` → `05_user_profiles.sql`.

## Option 2: One-liner

```bash
docker compose stop postgres-main && rm -rf postgres-main/data && docker compose up -d postgres-main
```

## Notes

- **Data loss**: Everything in the `postgres` database (CRM, telemetry, user_profiles, etc.) will be recreated from init scripts.
- **Other services**: If `auth-service` or others use this Postgres, they may need a restart after Postgres is up.
- **pgAdmin**: Existing connections/servers in pgAdmin will still work; only the data is replaced.
