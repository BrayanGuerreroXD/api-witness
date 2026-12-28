package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

// The change topics written by this package.
const (
	topicScenarios = "scenarios"
	topicSettings  = "settings"
)

// meta returns a value of the project's key table, or "".
func meta(ctx context.Context, db *store.DB, key string) (string, error) {
	var value string
	err := db.SQL().QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", key, err)
	}
	return value, nil
}

// setMeta stores a value and records a change of topic, unless it is empty.
func setMeta(ctx context.Context, db *store.DB, key, value, topic string) error {
	return db.WithTx(ctx, func(tx *sql.Tx) error {
		const put = `INSERT OR REPLACE INTO meta (key, value) VALUES (?, ?)`
		if _, err := tx.ExecContext(ctx, put, key, value); err != nil {
			return fmt.Errorf("save %s: %w", key, err)
		}
		if topic == "" {
			return nil
		}
		return store.Notify(tx, topic)
	})
}

// notify tells other processes that something under topic changed (AR-13).
func (s *Service) notify(ctx context.Context, id, topic string) error {
	db, err := s.db(ctx, id)
	if err != nil {
		return err
	}
	return wrap(db.WithTx(ctx, func(tx *sql.Tx) error { return store.Notify(tx, topic) }))
}
