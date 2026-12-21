// Keeps outstanding terminal completion callbacks on the initiating device.
// Identical approvals recover one immutable request across restarts and lost replies.
package persistence

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

const terminalCallbacksSchema = "CREATE TABLE terminal_callbacks(user TEXT, job TEXT, request BLOB NOT NULL, PRIMARY KEY(user,job)); CREATE TABLE chat_terminal_hosts(user TEXT,session TEXT,project TEXT NOT NULL,PRIMARY KEY(user,session));"

func (db *DB) RememberTerminalCallback(ctx context.Context, user string, q domain.WorkspaceRequest) (time.Time, error) {
	// The poller tracks the job independently of how Always Ask authorized it.
	// Reconnecting after a remembered approval can retry the same job as a repeat.
	if q.Action == "chat-terminal-remember-command" || q.Action == "chat-terminal-repeat-command" {
		q.Action = "chat-terminal-shared-command"
		q.Approved = true
	}
	body, err := json.Marshal(q)
	if err != nil {
		return time.Time{}, err
	}
	_, err = db.sql.ExecContext(ctx, "INSERT OR IGNORE INTO terminal_callbacks VALUES(?,?,?)", user, q.ID, body)
	if err != nil {
		return time.Time{}, err
	}
	var existing []byte
	err = db.sql.QueryRowContext(ctx, "SELECT request FROM terminal_callbacks WHERE user=? AND job=?", user, q.ID).Scan(&existing)
	if err != nil {
		return time.Time{}, err
	}
	var original domain.WorkspaceRequest
	err = json.Unmarshal(existing, &original)
	if err != nil {
		return time.Time{}, err
	}
	// Reconnecting can retry the same decision. Preserve its first execution deadline.
	q.Deadline = original.Deadline
	q.Decision = original.Decision
	body, err = json.Marshal(q)
	if err != nil {
		return time.Time{}, err
	}
	if !bytes.Equal(existing, body) {
		return time.Time{}, errors.New("terminal approval changed")
	}
	return original.Deadline, nil
}

type TerminalCompletion struct {
	Message, Mode string
	Failed        bool
}

// Embed the original request so callbacks saved before this version remain readable.
type TerminalCallback struct {
	domain.WorkspaceRequest
	Completion *TerminalCompletion `json:",omitempty"`
}

// Freeze the first observation before contacting a possibly unreachable owner.
// Compare the exact stored request so a stale poller cannot replace a completion.
func (db *DB) RecordTerminalCompletion(ctx context.Context, user string, q domain.WorkspaceRequest, result TerminalCompletion) error {
	if len(result.Message) > 4096 || user == "" || !domain.ValidID(q.ID) {
		return errors.New("invalid terminal completion")
	}
	old, err := json.Marshal(q)
	if err != nil {
		return err
	}
	body, err := json.Marshal(TerminalCallback{q, &result})
	if err != nil {
		return err
	}
	res, err := db.sql.ExecContext(ctx, "UPDATE terminal_callbacks SET request=? WHERE user=? AND job=? AND request=?", body, user, q.ID, old)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return errors.New("terminal callback changed")
	}
	return nil
}

func (db *DB) TerminalCallbacks(ctx context.Context, user string) ([]TerminalCallback, error) {
	rows, err := db.sql.QueryContext(ctx, "SELECT request FROM terminal_callbacks WHERE user=? ORDER BY job", user)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var out []TerminalCallback
	for rows.Next() {
		var raw []byte
		err = rows.Scan(&raw)
		if err != nil {
			return nil, err
		}
		var q TerminalCallback
		err = json.Unmarshal(raw, &q)
		if err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}
func (db *DB) ForgetTerminalCallback(ctx context.Context, user string, q TerminalCallback) error {
	if q.Completion == nil {
		return errors.New("terminal result pending")
	}
	body, err := json.Marshal(q)
	if err != nil {
		return err
	}
	_, err = db.sql.ExecContext(ctx, "DELETE FROM terminal_callbacks WHERE user=? AND job=? AND request=?", user, q.ID, body)
	return err
}
func (db *DB) OwnsChatWork(ctx context.Context, user string, a domain.ChatAddress) (bool, error) {
	var allowed bool
	err := db.sql.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM chat_work WHERE user=? AND project=? AND session=? AND turn=?)", user, a.Project, a.Session, a.Turn).Scan(&allowed)
	return allowed, err
}

func (db *DB) TerminalProject(ctx context.Context, user, session, choice string) (string, error) {
	if choice != "" {
		_, err := db.sql.ExecContext(ctx, "INSERT OR IGNORE INTO chat_terminal_hosts VALUES(?,?,?)", user, session, choice)
		if err != nil {
			return "", err
		}
	}
	var project string
	err := db.sql.QueryRowContext(ctx, "SELECT project FROM chat_terminal_hosts WHERE user=? AND session=?", user, session).Scan(&project)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err == nil && choice != "" && choice != project {
		return "", errors.New("this chat already has a terminal host")
	}
	return project, err
}
