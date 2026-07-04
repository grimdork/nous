package database

import (
	"fmt"
	"strings"
)

func BuildQuery(driver string, query string) string {
	if driver == "sqlite" {
		return query
	}
	var buf strings.Builder
	n := 0
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			n++
			fmt.Fprintf(&buf, "$%d", n)
		} else {
			buf.WriteByte(query[i])
		}
	}
	return buf.String()
}
