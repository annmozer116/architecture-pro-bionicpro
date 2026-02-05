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
