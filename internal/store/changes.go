package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// keptChanges is how many change rows are kept.
const keptChanges = 1000

// Change says that something about a topic was written. Surfaces poll for
// changes to notice what other processes did.
type Change struct {
	ID    int64
	Topic string
	At    time.Time
}

// Notify records a change of topic as part of tx, and drops the oldest rows.
func Notify(tx *sql.Tx, topic string) error {
	result, err := tx.Exec(`INSERT INTO changes (topic, at) VALUES (?, ?)`,
		topic, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("record change of %s: %w", topic, err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("record change of %s: %w", topic, err)
	}
	if _, err := tx.Exec(`DELETE FROM changes WHERE id <= ?`, id-keptChanges); err != nil {
		return fmt.Errorf("drop old changes: %w", err)
	}
	return nil
}

// ChangesSince returns the changes with an id above id, oldest first. Only the
// latest 1000 are kept, so a reader that is far behind must reload everything.
func (db *DB) ChangesSince(ctx context.Context, id int64) (changes []Change, err error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id, topic, at FROM changes WHERE id > ? ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("read changes: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		var change Change
		var at string
		if err := rows.Scan(&change.ID, &change.Topic, &at); err != nil {
			return nil, fmt.Errorf("read change: %w", err)
		}
		if change.At, err = time.Parse(time.RFC3339Nano, at); err != nil {
			return nil, fmt.Errorf("read change %d: %w", change.ID, err)
		}
		changes = append(changes, change)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read changes: %w", err)
	}
	return changes, nil
}
