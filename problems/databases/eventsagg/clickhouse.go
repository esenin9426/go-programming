package eventsagg

import (
	"context"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// DDL таблицы событий. MergeTree + ORDER BY по ключу запросов,
// PARTITION BY по месяцу — классика для логов и аналитики.
const EventsDDL = `
CREATE TABLE IF NOT EXISTS events (
    ts       DateTime64(3),
    user_id  UInt64,
    name     LowCardinality(String),
    duration Float64
) ENGINE = MergeTree
PARTITION BY toYYYYMM(ts)
ORDER BY (name, ts)`

type Event struct {
	TS       time.Time
	UserID   uint64
	Name     string
	Duration float64
}

// ClickHouseSink реализует Sink[Event] через нативный протокол (порт 9000).
type ClickHouseSink struct {
	conn driver.Conn
}

func OpenClickHouse(ctx context.Context, addr, user, password string) (*ClickHouseSink, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{Database: "default", Username: user, Password: password},
	})
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(ctx); err != nil {
		return nil, err
	}
	if err := conn.Exec(ctx, EventsDDL); err != nil {
		return nil, err
	}
	return &ClickHouseSink{conn: conn}, nil
}

func (s *ClickHouseSink) Write(ctx context.Context, events []Event) error {
	batch, err := s.conn.PrepareBatch(ctx, "INSERT INTO events")
	if err != nil {
		return err
	}
	for _, e := range events {
		if err := batch.Append(e.TS, e.UserID, e.Name, e.Duration); err != nil {
			batch.Abort()
			return err
		}
	}
	return batch.Send()
}

// TopEvent — строка аналитического отчёта.
type TopEvent struct {
	Name  string  `ch:"name"`
	Count uint64  `ch:"cnt"`
	P95   float64 `ch:"p95"`
}

// TopEvents — агрегация на стороне ClickHouse: считать в базе, а не в Go.
func (s *ClickHouseSink) TopEvents(ctx context.Context, since time.Time, limit int) ([]TopEvent, error) {
	var out []TopEvent
	err := s.conn.Select(ctx, &out, `
		SELECT name, count() AS cnt, quantile(0.95)(duration) AS p95
		FROM events
		WHERE ts >= ?
		GROUP BY name
		ORDER BY cnt DESC
		LIMIT ?`, since, limit)
	return out, err
}

func (s *ClickHouseSink) Close() error { return s.conn.Close() }
