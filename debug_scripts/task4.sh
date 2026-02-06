#!/usr/bin/env bash
# task5.sh — Deploy CDC stack for debugging (Postgres → Debezium → Kafka → ClickHouse)
# Use when data inserted in Postgres does not appear in ClickHouse: deploy in order and run checks.

set -e
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

# Load env (postgres, clickhouse credentials)
if [ -f .env ]; then
  set -a
  source .env
  set +a
fi
POSTGRES_USER="${POSTGRES_USER:-postgres}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-postgres123}"
CLICKHOUSE_USER="${CLICKHOUSE_USER:-admin}"
CLICKHOUSE_PASSWORD="${CLICKHOUSE_PASSWORD:-admin}"

COMPOSE="docker compose"
CONNECT_URL="${CONNECT_URL:-http://localhost:8087}"
CLICKHOUSE_HTTP="${CLICKHOUSE_HTTP:-http://localhost:8123}"

echo "=== CDC debug stack: deploy and verify ==="

# --- 1. Start Postgres first (needed for health and WAL) ---
echo "[1/6] Starting postgres-main..."
$COMPOSE up -d postgres-main
echo "      Waiting for Postgres to be healthy..."
for i in {1..30}; do
  if docker exec postgres_main pg_isready -U "$POSTGRES_USER" 2>/dev/null; then
    echo "      Postgres is ready."
    break
  fi
  [ "$i" -eq 30 ] && { echo "      ERROR: Postgres did not become ready."; exit 1; }
  sleep 2
done

# --- 2. Start Kafka ---
echo "[2/6] Starting Kafka..."
$COMPOSE up -d kafka
sleep 5
echo "      Kafka started (give it a few more seconds to accept connections)."
sleep 5

# --- 3. Start Kafka Connect (Debezium) ---
echo "[3/6] Starting Kafka Connect (Debezium)..."
$COMPOSE up -d kafka-connect
echo "      Waiting for Kafka Connect API..."
for i in {1..40}; do
  if curl -sf "$CONNECT_URL/connectors" >/dev/null 2>&1; then
    echo "      Kafka Connect is ready."
    break
  fi
  [ "$i" -eq 40 ] && { echo "      ERROR: Kafka Connect did not become ready."; exit 1; }
  sleep 3
done

# --- 4. Register Debezium connector (idempotent) ---
echo "[4/6] Registering Debezium PostgreSQL connector..."
$COMPOSE up -d kafka-connect-init
sleep 5
for i in {1..12}; do
  if curl -sf "$CONNECT_URL/connectors/postgres-main-cdc" >/dev/null 2>&1; then
    echo "      Connector postgres-main-cdc registered."
    break
  fi
  [ "$i" -eq 12 ] && echo "      WARNING: Connector may still be registering. Re-run: $COMPOSE run --rm kafka-connect-init"
  sleep 5
done
echo "      Connector status:"
curl -s "$CONNECT_URL/connectors/postgres-main-cdc/status" 2>/dev/null | head -15 || echo "      (check $CONNECT_URL/connectors)"

# --- 5. Start ClickHouse and init ---
echo "[5/6] Starting ClickHouse..."
$COMPOSE up -d clickhouse
echo "      Waiting for ClickHouse HTTP..."
for i in {1..30}; do
  if curl -sf "${CLICKHOUSE_HTTP}/ping" >/dev/null 2>&1; then
    echo "      ClickHouse is ready."
    break
  fi
  [ "$i" -eq 30 ] && { echo "      ERROR: ClickHouse did not become ready."; exit 1; }
  sleep 2
done

echo "[6/6] Running ClickHouse init (Kafka tables, MVs, view)..."
$COMPOSE up -d clickhouse-init
sleep 5

# --- Optional: AKHQ and ClickHouse UI ---
echo ""
echo "Starting AKHQ (Kafka UI) and ClickHouse UI..."
$COMPOSE up -d akhq clickhouse-ui 2>/dev/null || true

echo ""
echo "=== CDC stack is up. Diagnostic checklist (trace where data is lost) ==="
echo ""
echo "1. POSTGRES — confirm source data:"
echo "   docker exec -it postgres_main psql -U $POSTGRES_USER -d postgres -c \"SET search_path TO crm; SELECT COUNT(*) FROM customers; SELECT COUNT(*) FROM prostheses;\""
echo "   docker exec -it postgres_main psql -U $POSTGRES_USER -d postgres -c \"SET search_path TO telemetry; SELECT COUNT(*) FROM telemetry_raw_events;\""
echo ""
echo "2. DEBEZIUM CONNECTOR — must be RUNNING:"
echo "   curl -s $CONNECT_URL/connectors/postgres-main-cdc/status | jq"
echo "   If FAILED, check: curl -s $CONNECT_URL/connectors/postgres-main-cdc/status"
echo ""
echo "3. KAFKA TOPICS — messages should appear after inserts in Postgres:"
echo "   docker exec -it kafka /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server localhost:29092 --topic postgres_main.crm.customers --from-beginning --max-messages 1 --timeout-ms 5000"
echo "   Or open AKHQ: http://localhost:8088 → connection docker-kafka → Topics"
echo ""
echo "4. CLICKHOUSE STAGING — data from Kafka (Materialized Views):"
echo "   curl -s \"${CLICKHOUSE_HTTP}/?user=${CLICKHOUSE_USER}&password=${CLICKHOUSE_PASSWORD}\" --data \"SELECT count() FROM analytics.crm_customers_staging\""
echo "   curl -s \"${CLICKHOUSE_HTTP}/?user=${CLICKHOUSE_USER}&password=${CLICKHOUSE_PASSWORD}\" --data \"SELECT count() FROM analytics.crm_prostheses_staging\""
echo "   curl -s \"${CLICKHOUSE_HTTP}/?user=${CLICKHOUSE_USER}&password=${CLICKHOUSE_PASSWORD}\" --data \"SELECT count() FROM analytics.telemetry_events_staging\""
echo ""
echo "5. CLICKHOUSE VIEW (same structure as datamart):"
echo "   curl -s \"${CLICKHOUSE_HTTP}/?user=${CLICKHOUSE_USER}&password=${CLICKHOUSE_PASSWORD}\" --data \"SELECT * FROM analytics.customer_telemetry_mart_kafka LIMIT 5\""
echo ""
echo "6. INSERT TEST ROW (Postgres) then re-check steps 2–5 after a few seconds:"
echo "   docker exec -it postgres_main psql -U $POSTGRES_USER -d postgres -c \"SET search_path TO crm; INSERT INTO customers (name, email) VALUES ('cdc-test', 'cdc-test@example.com');\""
echo ""
echo "URLs: Postgres=localhost:5432, Kafka=localhost:9092, Connect=$CONNECT_URL, ClickHouse=${CLICKHOUSE_HTTP}, AKHQ=http://localhost:8088, ClickHouse UI=http://localhost:8081"
echo ""
echo "To tear down CDC stack (from project root): docker compose stop postgres-main kafka kafka-connect clickhouse akhq clickhouse-ui"
echo ""
