#!/usr/bin/env bash
# Restart ClickHouse so it re-reads from Kafka from the beginning (fixes "no data in ClickHouse").
# 1. Stop ClickHouse (releases Kafka consumer groups).
# 2. Reset consumer group offsets to earliest.
# 3. Start ClickHouse (with config.d/kafka_consumer.xml → auto_offset_reset=earliest for new connections).

set -e
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

COMPOSE="${COMPOSE:-docker compose}"
KAFKA_CONTAINER="${KAFKA_CONTAINER:-kafka}"
BOOTSTRAP="${KAFKA_BOOTSTRAP:-localhost:29092}"

echo "=== ClickHouse CDC restart: reset Kafka offsets and restart ==="

echo "[1/3] Stopping ClickHouse (so Kafka consumer groups can be reset)..."
$COMPOSE stop clickhouse
sleep 2

echo "[2/3] Resetting Kafka consumer group offsets to earliest..."
for spec in \
  "clickhouse_crm_customers:postgres_main.crm.customers" \
  "clickhouse_crm_prostheses:postgres_main.crm.prostheses" \
  "clickhouse_telemetry_events:postgres_main.telemetry.telemetry_raw_events"; do
  group="${spec%%:*}"
  topic="${spec#*:}"
  echo "      $group @ $topic"
  docker exec "$KAFKA_CONTAINER" /opt/kafka/bin/kafka-consumer-groups.sh \
    --bootstrap-server "$BOOTSTRAP" \
    --group "$group" \
    --topic "$topic" \
    --reset-offsets --to-earliest --execute 2>/dev/null || true
done

echo "[3/3] Starting ClickHouse..."
$COMPOSE start clickhouse

echo ""
echo "Done. Wait a few seconds, then check:"
echo "  curl -s 'http://localhost:8123/?user=admin&password=admin' --data \"SELECT count() FROM analytics.crm_customers_staging_1\""
echo ""
