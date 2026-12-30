package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Record only the stable ID or bounded catalog counts. A receipt shares
// the mutation transaction and never contains a preview token or image.
func artworkReceipt(ctx context.Context, tx *sql.Tx, now time.Time, j *JournalInput, result any) error {
	if j == nil {
		return nil
	}
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	entry := *j
	entry.ResultJSON = string(data)
	if err := recordJournalTx(ctx, tx, entry, now); err != nil {
		return err
	}
	var stored string
	if err := tx.QueryRowContext(ctx, "SELECT result_json FROM mutation_journal WHERE request_id=?", entry.RequestID).Scan(&stored); err != nil {
		return err
	}
	if stored != entry.ResultJSON {
		return ErrRevisionMismatch
	}
	return nil
}

func (d *Database) ReserveArtworkClear(ctx context.Context, now time.Time, j JournalInput) error {
	var id string
	return d.db.QueryRowContext(ctx, `INSERT INTO mutation_journal(request_id,operation,request_hash,result_json,actor,created_at)
 VALUES(?,?,?,?,?,?) RETURNING request_id`, j.RequestID, j.Operation, j.RequestHash, j.ResultJSON, j.Actor, instantUTC(now)).Scan(&id)
}

// A file deletion cannot participate in SQLite rollback. A crash after
// reservation leaves an explicitly indeterminate outcome. Never repeat
// deletion for that key, since replacement bytes could now exist.
func (d *Database) FinishArtworkClear(ctx context.Context, j JournalInput, result string) error {
	res, err := d.db.ExecContext(ctx, "UPDATE mutation_journal SET result_json=? WHERE request_id=? AND operation=? AND request_hash=? AND result_json=?", result, j.RequestID, j.Operation, j.RequestHash, j.ResultJSON)
	if err != nil {
		return fmt.Errorf("store: finish cache clear: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("store: missing cache clear reservation")
	}
	return nil
}
