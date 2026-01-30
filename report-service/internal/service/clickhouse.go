package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type Report struct {
	UserID    string    `json:"user_id"`
	ReportID  string    `json:"report_id"`
	Title     string    `json:"title"`
	Data      string    `json:"data"` // JSON string или текст отчета
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Telemetry struct {
	UserID    string    `json:"user_id"`
	ReportID  string    `json:"report_id"`
	Title     string    `json:"title"`
	Data      string    `json:"data"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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

func (s *ClickHouseService) GetUserReport(ctx context.Context, userID string) ([]Report, error) {
	query := fmt.Sprintf(`
		SELECT 
			*
		FROM %s.%s
		WHERE user_id = 1
		LIMIT 100
	`, s.cfg.database, s.cfg.table)

	rows, err := s.conn.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var reports []Report
	for rows.Next() {
		var r Report
		if err := rows.Scan(
			&r.UserID,
			&r.ReportID,
			&r.Title,
			&r.Data,
			&r.CreatedAt,
			&r.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		reports = append(reports, r)
	}

	return reports, nil
}

func (s *ClickHouseService) Close() error {
	return s.conn.Close()
}
