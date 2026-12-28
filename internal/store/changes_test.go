package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func TestChangesSince(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	err = db.WithTx(ctx, func(tx *sql.Tx) error {
		return errors.Join(Notify(tx, "facts"), Notify(tx, "runs"))
	})
	if err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	err = db.WithTx(ctx, func(tx *sql.Tx) error { return errors.Join(Notify(tx, "lost"), boom) })
	if !errors.Is(err, boom) {
		t.Fatalf("WithTx error = %v", err)
	}

	got, err := db.ChangesSince(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Topic != "facts" || got[1].Topic != "runs" || got[0].At.IsZero() {
		t.Fatalf("changes = %+v", got)
	}
	if after, err := db.ChangesSince(ctx, got[0].ID); err != nil || len(after) != 1 {
		t.Fatalf("after first = %+v, %v", after, err)
	}

	err = db.WithTx(ctx, func(tx *sql.Tx) error {
		for range keptChanges + 5 {
			if err := Notify(tx, "files"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	all, err := db.ChangesSince(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != keptChanges || all[len(all)-1].ID != keptChanges+7 {
		t.Errorf("kept %d changes, last id %d", len(all), all[len(all)-1].ID)
	}
}
