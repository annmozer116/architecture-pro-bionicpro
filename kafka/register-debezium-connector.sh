#!/bin/sh
set -e

KAFKA_CONNECT_URL="${KAFKA_CONNECT_URL:-http://kafka-connect:8083}"

echo "Waiting for Kafka Connect at $KAFKA_CONNECT_URL..."
until curl -sf "$KAFKA_CONNECT_URL/connectors" 2>/dev/null; do
  sleep 3
done

echo "Registering Debezium PostgreSQL connector (CRM + telemetry CDC)..."
curl -s -X POST -H "Content-Type: application/json" --data "{
  \"name\": \"postgres-main-cdc\",
  \"config\": {
    \"connector.class\": \"io.debezium.connector.postgresql.PostgresConnector\",
    \"database.hostname\": \"postgres-main\",
    \"database.port\": \"5432\",
    \"database.user\": \"${POSTGRES_USER}\",
    \"database.password\": \"${POSTGRES_PASSWORD}\",
    \"database.dbname\": \"postgres\",
    \"database.server.name\": \"postgres_main\",
    \"topic.prefix\": \"postgres_main\",
    \"plugin.name\": \"pgoutput\",
    \"table.include.list\": \"crm.customers,crm.prostheses,telemetry.telemetry_raw_events\",
    \"decimal.handling.mode\": \"string\",
    \"key.converter\": \"org.apache.kafka.connect.json.JsonConverter\",
    \"value.converter\": \"org.apache.kafka.connect.json.JsonConverter\"
  }
}" "$KAFKA_CONNECT_URL/connectors" || true

echo "Done."
