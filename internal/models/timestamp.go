package models

import (
	"fmt"
	"time"
)

func NewTimestamp(t time.Time) Timestamp {
	return Timestamp{Time: t}
}

func TimestampNow() Timestamp {
	return Timestamp{Time: time.Now().UTC()}
}

func ParseTimestamp(s string) (Timestamp, error) {
	t := Timestamp{}
	err := t.Scan(s)
	if err != nil {
		return t, fmt.Errorf("parsing timestamp: %w", err)
	}
	return t, nil
}
