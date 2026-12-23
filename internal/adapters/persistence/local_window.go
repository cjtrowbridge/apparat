// Serialize the placement change and its reconnect receipt in one transaction.
// The most recent receipt is enough for this replaceable snapshot. An older
// request must resync on conflict and cannot overwrite a newer placement.
package persistence

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type windowReceipt struct {
	ID       string
	Revision uint64
}

func readWindow(ctx context.Context, tx *sql.Tx) (domain.WindowSnapshot, string, error) {
	var result domain.WindowSnapshot
	var receipt windowReceipt
	var raw string
	err := tx.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key='window_receipt'").Scan(&raw)
	if err == nil {
		err = json.Unmarshal([]byte(raw), &receipt)
		if err != nil || receipt.Revision == 0 {
			return result, "", errors.New("invalid window receipt")
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return result, "", err
	}
	result.Revision = receipt.Revision
	w := &result.State
	err = tx.QueryRowContext(ctx, "SELECT width,height,x,y,maximized,monitor FROM desktop_window WHERE id=1").Scan(&w.Width, &w.Height, &w.X, &w.Y, &w.Maximized, &w.Monitor)
	if errors.Is(err, sql.ErrNoRows) && receipt.Revision == 0 {
		err = nil
	}
	return result, receipt.ID, err
}

func (db *DB) ReadWindow(ctx context.Context) (domain.WindowSnapshot, error) {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return domain.WindowSnapshot{}, err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	v, _, err := readWindow(ctx, tx)
	return v, err
}

func (db *DB) ChangeWindow(ctx context.Context, edit domain.WindowEdit) (domain.WindowSnapshot, error) {
	if len(edit.ID) != 32 {
		return domain.WindowSnapshot{}, domain.ErrWindowInvalid
	}
	_, err := hex.DecodeString(edit.ID)
	if err != nil {
		return domain.WindowSnapshot{}, domain.ErrWindowInvalid
	}
	return db.writeWindow(ctx, edit, true)
}

func (db *DB) writeWindow(ctx context.Context, edit domain.WindowEdit, conditional bool) (domain.WindowSnapshot, error) {
	var empty domain.WindowSnapshot
	w := edit.State
	if w.Width <= 0 || w.Height <= 0 || len(w.Monitor) > 1024 {
		return empty, domain.ErrWindowInvalid
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return empty, err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	current, id, err := readWindow(ctx, tx)
	if err != nil {
		return empty, err
	}
	if conditional && edit.ID == id {
		if edit.State == current.State && edit.Base == current.Revision-1 {
			return current, nil
		}
		return empty, domain.ErrWindowConflict
	}
	if conditional && edit.Base != current.Revision {
		return empty, domain.ErrWindowConflict
	}
	next := domain.WindowSnapshot{Revision: current.Revision + 1, State: w}
	if next.Revision == 0 {
		return empty, domain.ErrWindowConflict
	}
	raw, err := json.Marshal(windowReceipt{ID: edit.ID, Revision: next.Revision})
	if err != nil {
		return empty, err
	}
	_, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO desktop_window VALUES(1,?,?,?,?,?,?)", w.Width, w.Height, w.X, w.Y, w.Maximized, w.Monitor)
	if err != nil {
		return empty, err
	}
	_, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime VALUES('window_receipt',?,?)", string(raw), time.Now().UnixMilli())
	if err != nil {
		return empty, err
	}
	err = tx.Commit()
	if err != nil {
		return empty, err
	}
	return next, nil
}

// ChangeDisplay admits only local presentation changes. Model selection,
// downloads and cluster policy require their own authority.
func (db *DB) ChangeDisplay(ctx context.Context, edit domain.DisplayEdit) error {
	return db.ChangePreferenceSnapshot(ctx, edit, false)
}

func validateDisplayEdit(edit domain.DisplayEdit, personal bool) error {
	_, err := hex.DecodeString(edit.ID)
	if err != nil || len(edit.ID) != 32 || !edit.State.Valid() || !edit.Base.Valid() ||
		!personal && (edit.State.Thinking != edit.Base.Thinking || edit.State.TitleModel != edit.Base.TitleModel ||
			edit.State.DownloadTitleModel != edit.Base.DownloadTitleModel) {
		return domain.ErrWindowInvalid
	}
	return nil
}

func displayReceiptKey(id string) string {
	return "display_accepted/v1/" + id
}

func displayDigest(edit domain.DisplayEdit) (string, error) {
	body, err := json.Marshal(edit)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

// Move a legacy last receipt into the durable index before replacing it.
func retainDisplayEdit(ctx context.Context, tx *sql.Tx, edit domain.DisplayEdit) error {
	digest, err := displayDigest(edit)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO local_runtime VALUES(?,?,?) ON CONFLICT(key) DO NOTHING", displayReceiptKey(edit.ID), digest, time.Now().UnixMilli())
	return err
}

func lastDisplayEdit(ctx context.Context, tx *sql.Tx) (domain.DisplayEdit, error) {
	var prior domain.DisplayEdit
	var raw string
	err := tx.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key='display_receipt'").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return prior, nil
	}
	if err != nil {
		return prior, err
	}
	err = json.Unmarshal([]byte(raw), &prior)
	if err == nil {
		err = validateDisplayEdit(prior, true)
	}
	return prior, err
}

// CheckDisplayEdit confirms past acceptance only. Read the current preferences
// separately because another client may already have replaced this result.
func (db *DB) CheckDisplayEdit(ctx context.Context, edit domain.DisplayEdit) error {
	err := validateDisplayEdit(edit, false)
	if err != nil {
		return err
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	prior, err := lastDisplayEdit(ctx, tx)
	if err != nil {
		return err
	}
	if prior == edit {
		return nil
	}
	if prior.ID == edit.ID {
		return domain.ErrWindowConflict
	}
	return checkPastDisplayEdit(ctx, tx, edit)
}

func checkPastDisplayEdit(ctx context.Context, tx *sql.Tx, edit domain.DisplayEdit) error {
	var recorded string
	err := tx.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", displayReceiptKey(edit.ID)).Scan(&recorded)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrDisplayUnknown
	}
	if err != nil {
		return err
	}
	want, err := displayDigest(edit)
	if err != nil {
		return err
	}
	if recorded != want {
		return domain.ErrWindowConflict
	}
	return nil
}

func (db *DB) ChangePreferenceSnapshot(ctx context.Context, edit domain.DisplayEdit, personal bool) error {
	err := validateDisplayEdit(edit, personal)
	if err != nil {
		return err
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	current, err := readPreferences(ctx, tx)
	if err != nil {
		return err
	}
	prior, err := lastDisplayEdit(ctx, tx)
	if err != nil {
		return err
	}
	if prior.ID == edit.ID {
		if prior == edit && current == prior.State {
			return nil
		}
		return domain.ErrWindowConflict
	}
	if current != edit.Base {
		return domain.ErrWindowConflict
	}
	err = checkPastDisplayEdit(ctx, tx, edit)
	if err == nil {
		return domain.ErrWindowConflict
	}
	if !errors.Is(err, domain.ErrDisplayUnknown) {
		return err
	}
	if prior.ID != "" {
		err = retainDisplayEdit(ctx, tx, prior)
		if err != nil {
			return err
		}
	}
	err = retainDisplayEdit(ctx, tx, edit)
	if err != nil {
		return err
	}
	err = writePreferences(ctx, tx, edit.State)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(edit)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime VALUES('display_receipt',?,?)", string(payload), time.Now().UnixMilli())
	if err != nil {
		return err
	}
	return tx.Commit()
}
