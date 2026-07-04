package models

import (
	"database/sql/driver"
	"fmt"
	"time"
)

type Timestamp struct {
	time.Time
}

func (t *Timestamp) Value() (driver.Value, error) {
	if t == nil || t.Time.IsZero() {
		return nil, nil
	}
	return t.Time, nil
}

func (t *Timestamp) Scan(value any) error {
	if value == nil {
		t.Time = time.Time{}
		return nil
	}
	switch v := value.(type) {
	case time.Time:
		t.Time = v
		return nil
	case int64:
		t.Time = time.Unix(v, 0)
		return nil
	case float64:
		t.Time = time.Unix(int64(v), 0)
		return nil
	case string:
		for _, f := range []string{
			"2006-01-02T15:04:05Z",
			"2006-01-02 15:04:05",
			"2006-01-02T15:04:05Z07:00",
			"2006-01-02T15:04:05.999999999Z07:00",
			time.RFC3339,
			time.RFC3339Nano,
		} {
			if pt, err := time.Parse(f, v); err == nil {
				t.Time = pt
				return nil
			}
		}
		return fmt.Errorf("cannot parse timestamp: %s", v)
	case []byte:
		return t.Scan(string(v))
	default:
		return fmt.Errorf("cannot scan %T into Timestamp", value)
	}
}
