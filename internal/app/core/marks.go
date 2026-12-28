package core

import (
	"context"
	"fmt"
)

// marks says which facts have an accepted hypothesis or observations, so that
// the views of many facts need no query for each of the others.
func (db *projectDB) marks(ctx context.Context) (accepted, observed map[string]bool, err error) {
	read := func(query string) (map[string]bool, error) {
		rows, err := db.SQL().QueryContext(ctx, query)
		if err != nil {
			return nil, fmt.Errorf("read marks: %w", err)
		}
		defer func() { _ = rows.Close() }()
		out := map[string]bool{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return nil, fmt.Errorf("read mark: %w", err)
			}
			out[id] = true
		}
		return out, rows.Err()
	}
	accepted, err = read(`SELECT substr(key, 10) FROM meta WHERE key LIKE 'accepted:%' AND value <> ''`)
	if err != nil {
		return nil, nil, err
	}
	observed, err = read(`SELECT DISTINCT fact_id FROM observations`)
	return accepted, observed, err
}
