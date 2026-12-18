// Saves per-turn host observations on the viewing device under its signed-in user.
// A later observation updates the same child row and completed chats retain the last outcome.
package persistence

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

const planningChecksSchema = `CREATE TABLE planning_checks(user TEXT, session TEXT, turn TEXT, job TEXT, host TEXT, task TEXT, label TEXT, state TEXT, PRIMARY KEY(user,session,turn,job,host,task));`

func (db *DB) PlanningChecks(ctx context.Context, user, session string) ([]domain.PlanningCheck, error) {
	rows, err := db.sql.QueryContext(ctx, "SELECT turn,job,host,task,label,state FROM planning_checks WHERE user=? AND session=? AND NOT EXISTS(SELECT 1 FROM claimed_workers w JOIN device_participation p ON p.cluster=w.cluster AND p.target=w.worker WHERE w.owner=planning_checks.user AND w.worker=planning_checks.host AND p.paused=1 AND planning_checks.task='connect') ORDER BY turn,job,task,label,host", user, session)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var checks []domain.PlanningCheck
	for rows.Next() {
		var c domain.PlanningCheck
		err = rows.Scan(&c.Turn, &c.Job, &c.Host, &c.Task, &c.Label, &c.State)
		if err != nil {
			return nil, err
		}
		checks = append(checks, c)
	}
	return checks, rows.Err()
}

func (db *DB) SavePlanningCheck(ctx context.Context, user, session string, c domain.PlanningCheck) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO planning_checks VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(user,session,turn,job,host,task) DO UPDATE SET label=excluded.label,state=excluded.state WHERE state<>excluded.state OR label<>excluded.label`, user, session, c.Turn, c.Job, c.Host, c.Task, c.Label, c.State)
	return err
}
