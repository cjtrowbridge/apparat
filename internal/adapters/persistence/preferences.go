// Stores node-local display preferences separately from desktop placement.
// Each upsert atomically replaces one complete snapshot.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"math"
	"strconv"
)

const preferencesSchema = `
CREATE TABLE preferences(id INTEGER PRIMARY KEY CHECK(id=1), theme TEXT NOT NULL,font INTEGER NOT NULL,scale INTEGER NOT NULL,landing TEXT NOT NULL,overlay INTEGER NOT NULL);
CREATE TABLE desktop_window(id INTEGER PRIMARY KEY CHECK(id=1),width INTEGER NOT NULL,height INTEGER NOT NULL,x INTEGER NOT NULL,y INTEGER NOT NULL,maximized INTEGER NOT NULL,monitor TEXT NOT NULL);`

func (db *DB) Preferences(ctx context.Context) (domain.Preferences, error) {
	return readPreferences(ctx, db.sql)
}

type preferenceReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readPreferences(ctx context.Context, db preferenceReader) (domain.Preferences, error) {
	p := domain.DefaultPreferences()
	err := db.QueryRowContext(ctx, "SELECT theme,font,scale,landing,overlay,placement,spoken_choices,title_model,download_title_model,thinking FROM preferences WHERE id=1").Scan(&p.Theme, &p.Font, &p.Scale, &p.Landing, &p.Overlay, &p.Placement, &p.SpokenChoices, &p.TitleModel, &p.DownloadTitleModel, &p.Thinking)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.DefaultPreferences(), nil
	}
	if err == nil && !p.Valid() {
		return domain.DefaultPreferences(), errors.New("invalid stored preferences")
	}
	return p, err
}
func (db *DB) SavePreferences(ctx context.Context, p domain.Preferences) error {
	if !p.Valid() {
		return errors.New("invalid preferences")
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
	if prior.ID != "" {
		err = retainDisplayEdit(ctx, tx, prior)
		if err != nil {
			return err
		}
	}
	err = writePreferences(ctx, tx, p)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM local_runtime WHERE key='display_receipt'")
	if err != nil {
		return err
	}
	return tx.Commit()
}

func writePreferences(ctx context.Context, tx *sql.Tx, p domain.Preferences) error {
	_, err := tx.ExecContext(ctx, "INSERT OR REPLACE INTO preferences VALUES(1,?,?,?,?,?,?,?,?,?,?)", p.Theme, p.Font, p.Scale, p.Landing, p.Overlay, p.Placement, p.SpokenChoices, p.TitleModel, p.DownloadTitleModel, p.Thinking)
	return err
}
func (db *DB) WindowState(ctx context.Context) (domain.WindowState, error) {
	var w domain.WindowState
	err := db.sql.QueryRowContext(ctx, "SELECT width,height,x,y,maximized,monitor FROM desktop_window WHERE id=1").Scan(&w.Width, &w.Height, &w.X, &w.Y, &w.Maximized, &w.Monitor)
	if errors.Is(err, sql.ErrNoRows) {
		return w, nil
	}
	return w, err
}
func (db *DB) SaveWindowState(ctx context.Context, w domain.WindowState) error {
	_, err := db.writeWindow(ctx, domain.WindowEdit{State: w}, false)
	return err
}

func (db *DB) SpeechModel(ctx context.Context) (string, error) {
	var id string
	err := db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key='speech_model'").Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}
func (db *DB) SetSpeechModel(ctx context.Context, id string) error {
	_, err := db.sql.ExecContext(ctx, "INSERT INTO local_runtime VALUES('speech_model',?,0) ON CONFLICT(key) DO UPDATE SET value=excluded.value", id)
	return err
}

// OllamaPort returns zero on first use so the monitor selects the standard port.
func (db *DB) OllamaPort(ctx context.Context) (int, error) {
	var value int
	err := db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key='ollama_loopback_port'").Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return value, err
}
func (db *DB) SaveOllamaPort(ctx context.Context, port int) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO local_runtime VALUES('ollama_loopback_port',?,0) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, port)
	return err
}

// CPUBaseline reserves the node-local key before measuring so simultaneous
// first launches sharing the database run only one benchmark.
func (db *DB) CPUBaseline(ctx context.Context, measure func() float64) (float64, error) {
	const key = "cpu_fp32_per_second"
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	res, err := tx.ExecContext(ctx, "INSERT INTO local_runtime VALUES(?,0,0) ON CONFLICT(key) DO NOTHING", key)
	if err != nil {
		return 0, err
	}
	inserted, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	var rate float64
	if inserted == 1 {
		rate = measure()
		if !(rate > 0) || math.IsInf(rate, 0) {
			return 0, errors.New("invalid CPU benchmark result")
		}
		_, err = tx.ExecContext(ctx, "UPDATE local_runtime SET value=? WHERE key=?", strconv.FormatFloat(rate, 'g', -1, 64), key)
	} else {
		err = tx.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", key).Scan(&rate)
	}
	if err != nil {
		return 0, err
	}
	return rate, tx.Commit()
}

func (db *DB) LoadModelSetups(ctx context.Context) (map[string]domain.ModelSetup, error) {
	var data string
	err := db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key='model_setups'").Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out map[string]domain.ModelSetup
	err = json.Unmarshal([]byte(data), &out)
	return out, err
}

func (db *DB) SaveModelSetups(ctx context.Context, results map[string]domain.ModelSetup) error {
	data, err := json.Marshal(results)
	if err != nil {
		return err
	}
	_, err = db.sql.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime(key,value,updated_at_ms) VALUES('model_setups',?,0)", string(data))
	return err
}

// SaveTransferReplica accepts only a newer revision from the authenticated owner.
// Each user/device scope is separate. Replica rows never grant installer access.
func (db *DB) SaveTransferReplica(ctx context.Context, scope, owner, tag string, value domain.ModelSetup) error {
	if value.Revision <= 0 || len(owner) != 43 || domain.ApprovedModel(tag, "decision-generation")+domain.ApprovedModel(tag, "text-generation") == 0 {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil || len(data) > 2048 {
		return errors.New("invalid transfer status")
	}
	key := "model-transfer/" + scope + "/" + owner + "/" + tag
	_, err = db.sql.ExecContext(ctx, `INSERT INTO local_runtime(key,value,updated_at_ms) VALUES(?,?,?)
 ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at_ms=excluded.updated_at_ms WHERE excluded.updated_at_ms>local_runtime.updated_at_ms`, key, string(data), value.Revision)
	return err
}

func (db *DB) TransferReplica(ctx context.Context, scope, owner, tag string) domain.ModelSetup {
	var raw string
	var v domain.ModelSetup
	err := db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", "model-transfer/"+scope+"/"+owner+"/"+tag).Scan(&raw)
	if err == nil {
		_ = json.Unmarshal([]byte(raw), &v)
	}
	return v
}

// A model admission is immutable even after another attempt replaces its
// progress display. Retain only the operation ID and a scoped request digest.
func (db *DB) CheckModelAdmission(ctx context.Context, id, digest string) error {
	var stored string
	err := db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", "model-admission/v1/"+id).Scan(&stored)
	if err != nil || digest == "" || stored != digest {
		return domain.ErrSetupChanged
	}
	return nil
}

func (db *DB) AdmitModelSetup(ctx context.Context, previous, id, digest string, results map[string]domain.ModelSetup) error {
	if id == "" || digest == "" {
		return domain.ErrSetupChanged
	}
	data, err := json.Marshal(results)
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
	// An upgraded worker may have a displayed attempt from before admission
	// receipts existed. Fence its ID when replacing that display.
	if previous != "" {
		_, err = tx.ExecContext(ctx, "INSERT OR IGNORE INTO local_runtime VALUES(?,'',0)", "model-admission/v1/"+previous)
		if err != nil {
			return err
		}
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO local_runtime VALUES(?,?,0) ON CONFLICT(key) DO NOTHING", "model-admission/v1/"+id, digest)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return domain.ErrSetupChanged
	}
	_, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime VALUES('model_setups',?,0)", string(data))
	if err != nil {
		return err
	}
	return tx.Commit()
}
