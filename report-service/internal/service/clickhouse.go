package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

// MartRow represents one row from customer_telemetry_mart (ClickHouse).
type MartRow struct {
	EventDate           time.Time `json:"event_date"`
	CustomerID          uint32    `json:"customer_id"`
	CustomerName        string    `json:"customer_name"`
	CustomerEmail       string    `json:"customer_email"`
	ProsthesisID        uint32    `json:"prosthesis_id"`
	ProsthesisModel     string    `json:"prosthesis_model"`
	InstallationDate    time.Time `json:"installation_date"`
	LastCalibrationDate time.Time `json:"last_calibration_date"`
	TotalEvents         uint32    `json:"total_events"`
	AvgResponseTimeMs   float32   `json:"avg_response_time_ms"`
	AvgSignalQuality    float32   `json:"avg_signal_quality"`
	AvgBatteryLevel     float32   `json:"avg_battery_level"`
	SuccessRate         uint32    `json:"success_rate"`
	GrabCount           uint32    `json:"grab_count"`
	ReleaseCount        uint32    `json:"release_count"`
	PointCount          uint32    `json:"point_count"`
	SlowResponsesCount  uint32    `json:"slow_responses_count"`
	FailedActionsCount  uint32    `json:"failed_actions_count"`
	LowBatteryEvents    uint32    `json:"low_battery_events"`
	EtlProcessedAt      time.Time `json:"etl_processed_at"`
	EtlBatchID          string    `json:"etl_batch_id"`
}

type ClickHouseService struct {
	conn clickhouse.Conn
	cfg  struct {
		database string
		table    string
	}
}

func NewClickHouseService(dsn, database, table string) (*ClickHouseService, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{dsn},
		Auth: clickhouse.Auth{
			Database: database,
			Username: "admin",
			Password: "admin",
		},
		DialTimeout: 10 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ClickHouse: %w", err)
	}

	if err := conn.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping ClickHouse: %w", err)
	}

	return &ClickHouseService{
		conn: conn,
		cfg: struct {
			database string
			table    string
		}{
			database: database,
			table:    table,
		},
	}, nil
}

// GetMartData returns rows from customer_telemetry_mart for the given email and date range.
// Only data for the user's prostheses (by customer_email) is returned.
func (s *ClickHouseService) GetMartData(ctx context.Context, startDate, endDate time.Time, customerEmail string) ([]MartRow, error) {
	query := fmt.Sprintf(`
		SELECT
			event_date,
			customer_id,
			customer_name,
			customer_email,
			prosthesis_id,
			prosthesis_model,
			installation_date,
			last_calibration_date,
			total_events,
			avg_response_time_ms,
			avg_signal_quality,
			avg_battery_level,
			success_rate,
			grab_count,
			release_count,
			point_count,
			slow_responses_count,
			failed_actions_count,
			low_battery_events,
			etl_processed_at,
			etl_batch_id
		FROM %s.%s
		WHERE customer_email = ?
		  AND event_date >= ?
		  AND event_date <= ?
		ORDER BY event_date, prosthesis_id
	`, s.cfg.database, s.cfg.table)

	rows, err := s.conn.Query(ctx, query, customerEmail, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("query mart: %w", err)
	}
	defer rows.Close()

	var result []MartRow
	for rows.Next() {
		var row MartRow
		if err := rows.Scan(
			&row.EventDate,
			&row.CustomerID,
			&row.CustomerName,
			&row.CustomerEmail,
			&row.ProsthesisID,
			&row.ProsthesisModel,
			&row.InstallationDate,
			&row.LastCalibrationDate,
			&row.TotalEvents,
			&row.AvgResponseTimeMs,
			&row.AvgSignalQuality,
			&row.AvgBatteryLevel,
			&row.SuccessRate,
			&row.GrabCount,
			&row.ReleaseCount,
			&row.PointCount,
			&row.SlowResponsesCount,
			&row.FailedActionsCount,
			&row.LowBatteryEvents,
			&row.EtlProcessedAt,
			&row.EtlBatchID,
		); err != nil {
			return nil, fmt.Errorf("scan mart row: %w", err)
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (s *ClickHouseService) Close() error {
	return s.conn.Close()
}
