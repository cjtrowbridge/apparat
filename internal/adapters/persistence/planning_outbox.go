// Preserves pending planning sends and renames on the originating signed-in device.
// Stable request bodies survive GUI restarts and lost acknowledgements.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"reflect"
)

const planningOutboxSchema = `CREATE TABLE planning_outbox(seq INTEGER PRIMARY KEY,user TEXT,body BLOB,UNIQUE(user,body));`

type PlanningEntry struct {
	Received  bool `json:",omitempty"`
	Seq       int64
	Operation string
	Request   domain.GlobalRequest
}

func (db *DB) SavePlanning(ctx context.Context, user, op string, q domain.GlobalRequest) error {
	b, err := json.Marshal(PlanningEntry{Operation: op, Request: q})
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
	if op == "global-post" && q.Session != "" && q.Turn != "" {
		// The runtime enriches each send from the current inventory. Keep the
		// first snapshot, bindings and sequence when a display retries.
		var raw []byte
		err = tx.QueryRowContext(ctx, `SELECT body FROM planning_outbox
			WHERE user=? AND json_extract(CAST(body AS TEXT),'$.Operation')='global-post'
			AND json_extract(CAST(body AS TEXT),'$.Request.Session')=?
			AND json_extract(CAST(body AS TEXT),'$.Request.Turn')=? ORDER BY seq LIMIT 1`, user, q.Session, q.Turn).Scan(&raw)
		if err == nil {
			var previous PlanningEntry
			err = json.Unmarshal(raw, &previous)
			if err != nil {
				return err
			}
			q.Knowledge = previous.Request.Knowledge
			q.TitleModel = previous.Request.TitleModel
			if !reflect.DeepEqual(previous.Request, q) {
				return errors.New("pending turn already has different content or settings")
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	// Replicas can acknowledge the same entry after an earlier reply emptied
	// the queue. Never give a later send the sequence held by that reply.
	// Include existing rows from installations predating the durable counter.
	_, err = tx.ExecContext(ctx, `INSERT INTO planning_outbox(seq,user,body)
		VALUES (1 + max(coalesce((SELECT max(seq) FROM planning_outbox),0),
		  coalesce((SELECT CAST(value AS INTEGER) FROM local_runtime WHERE key='planning_outbox_seq'),0)),?,?)
		ON CONFLICT(user,body) DO NOTHING`, user, b)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (db *DB) PlanningEntries(ctx context.Context, user string) ([]PlanningEntry, error) {
	rows, err := db.sql.QueryContext(ctx, "SELECT seq,body,received FROM planning_outbox WHERE user=? ORDER BY seq", user)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var out []PlanningEntry
	for rows.Next() {
		var b []byte
		var seq int64
		var received bool
		err = rows.Scan(&seq, &b, &received)
		var e PlanningEntry
		if err == nil {
			err = json.Unmarshal(b, &e)
		}
		if err != nil {
			return nil, err
		}
		e.Received = received
		e.Seq = seq
		out = append(out, e)
	}
	return out, rows.Err()
}
func (db *DB) AcknowledgePlanning(ctx context.Context, seq int64, user string) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	// Record the highest removed sequence in the same transaction, including
	// when the very first action after upgrade is a legacy acknowledgment.
	_, err = tx.ExecContext(ctx, `INSERT INTO local_runtime(key,value,updated_at_ms)
		SELECT 'planning_outbox_seq',CAST(seq AS TEXT),unixepoch('subsec')*1000
		FROM planning_outbox WHERE seq=? AND user=?
		ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at_ms=excluded.updated_at_ms
		WHERE CAST(local_runtime.value AS INTEGER)<CAST(excluded.value AS INTEGER)`, seq, user)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM planning_outbox WHERE seq=? AND user=?", seq, user)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// SessionHome is immutable across membership changes and lost submission acknowledgements.
func (db *DB) SessionHome(ctx context.Context, user, id, fallback string) (string, error) {
	if fallback != "" {
		_, err := db.sql.ExecContext(ctx, "INSERT OR IGNORE INTO session_homes VALUES(?,?,?)", user, id, fallback)
		if err != nil {
			return "", err
		}
	}
	var home string
	err := db.sql.QueryRowContext(ctx, "SELECT worker FROM session_homes WHERE user=? AND session=?", user, id).Scan(&home)
	return home, err
}

func (db *DB) MarkPlanningReceived(ctx context.Context, user string, seq int64) error {
	_, err := db.sql.ExecContext(ctx, "UPDATE planning_outbox SET received=1,acknowledged_ms=unixepoch('subsec')*1000 WHERE user=? AND seq=? AND received=0", user, seq)
	return err
}

// PlanningHome resolves queued edits without loading a transcript into the client.
// Preserve a locally pinned writer. Readers that never posted use the replica's home.
func (db *DB) PlanningHome(ctx context.Context, user, id string) (string, error) {
	var home string
	err := db.sql.QueryRowContext(ctx, `SELECT coalesce(
		(SELECT worker FROM session_homes WHERE user=?1 AND session=?2),
		(SELECT json_extract(CAST(body AS TEXT),'$.Home') FROM global_chats WHERE user=?1 AND session=?2),
		'')`, user, id).Scan(&home)
	return home, err
}
