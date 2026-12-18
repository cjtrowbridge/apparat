// Persists independent title jobs alongside immutable model packets.
// Each session can schedule one title, including across restarts and duplicate sends.
package persistence

import (
	"context"
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

const sessionTitleSchema = `
ALTER TABLE preferences ADD COLUMN title_model TEXT NOT NULL DEFAULT 'qwen3.5:2b';
ALTER TABLE preferences ADD COLUMN download_title_model INTEGER NOT NULL DEFAULT 0;
CREATE TABLE session_titles(project TEXT,session TEXT,turn TEXT,user TEXT,pool TEXT,job TEXT,base TEXT,PRIMARY KEY(project,session));`

type SessionTitle struct {
	ChatWork
	Job, Base string
}

func (db *DB) QueueSessionTitle(ctx context.Context, w SessionTitle, packet domain.ChatRequest) error {
	body, err := json.Marshal(packet)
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
	r, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO session_titles VALUES(?,?,?,?,?,?,?)", w.Project, w.Session, w.Turn, w.User, w.Pool, w.Job, w.Base)
	if err != nil {
		return err
	}
	count, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if count != 0 {
		_, err = tx.ExecContext(ctx, "INSERT INTO chat_packets(job,body) VALUES(?,?)", w.Job, body)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (db *DB) SessionTitles(ctx context.Context) ([]SessionTitle, error) {
	rows, err := db.sql.QueryContext(ctx, "SELECT project,session,turn,user,pool,job,base FROM session_titles")
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var out []SessionTitle
	for rows.Next() {
		var w SessionTitle
		err = rows.Scan(&w.Project, &w.Session, &w.Turn, &w.User, &w.Pool, &w.Job, &w.Base)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
func (db *DB) FinishSessionTitle(ctx context.Context, job string) error {
	_, err := db.sql.ExecContext(ctx, "DELETE FROM session_titles WHERE job=?", job)
	return err
}
