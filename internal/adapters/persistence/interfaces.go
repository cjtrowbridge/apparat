// Serialize desktop listener selections with the daemon's existing database.
// Keep legacy inbound-only grants narrow even when editing another interface.
package persistence

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

const listenerIDs = "listener_ids_v1"

type interfacePolicy struct {
	domain.NetworkInterfaces
	values map[string]string
	ids    map[string]string
}

func readInterfaces(ctx context.Context, tx directoryReader) (interfacePolicy, error) {
	var state interfacePolicy
	rows, err := tx.QueryContext(ctx, "SELECT key,value FROM local_runtime WHERE key IN ('bootstrap_grants_v1','bootstrap_enabled','mesh_transit','listener_ids_v1')")
	if err != nil {
		return state, err
	}
	defer func() {
		_ = rows.Close()
	}()
	values := map[string]string{}
	for rows.Next() {
		var key, value string
		err = rows.Scan(&key, &value)
		if err != nil {
			return state, err
		}
		values[key] = value
	}
	if rows.Err() != nil {
		return state, rows.Err()
	}
	state.values = values
	enabled, present := values["bootstrap_enabled"]
	if !present || enabled == "1" {
		for key, target := range map[string]*[]string{"bootstrap_grants_v1": &state.Selected, "mesh_transit": &state.Transit} {
			raw, found := values[key]
			if found && json.Unmarshal([]byte(raw), target) != nil {
				return state, errors.New("invalid stored interface selection")
			}
		}
		state.Transit = slices.DeleteFunc(state.Transit, func(key string) bool {
			return !slices.Contains(state.Selected, key)
		})
	}
	raw, ok := values[listenerIDs]
	if ok {
		if json.Unmarshal([]byte(raw), &state.ids) != nil || state.ids == nil {
			return state, errors.New("invalid listener IDs")
		}
	}
	return state, nil
}

// Match the Linux helper. IDs never authorize a profile on their own.
// Unchanged legacy selections keep running across the first scoped edit.
func (p interfacePolicy) grants(mesh bool) map[string]string {
	keys, prefix := p.Selected, "in:"
	if mesh {
		keys, prefix = p.Transit, "mesh:"
	}
	grants := make(map[string]string, len(keys))
	for _, key := range keys {
		if key == "" {
			continue
		}
		id, found := p.ids[prefix+key]
		if !found {
			id = "legacy"
		}
		if id != "" {
			grants[key] = id
		}
	}
	return grants
}

func (db *DB) ListenerGrants(ctx context.Context, mesh bool) (map[string]string, error) {
	state, err := readInterfaces(ctx, db.sql)
	if err != nil {
		return nil, err
	}
	return state.grants(mesh), nil
}

func (p interfacePolicy) nextIDs(edit *domain.NetworkInterfaces) string {
	ids := make(map[string]string)
	fresh := rand.Text()
	keep := func(keys []string, prefix string, previous map[string]string) {
		for _, key := range keys {
			id := previous[key]
			if id == "" {
				id = fresh
			}
			ids[prefix+key] = id
		}
	}
	keep(edit.Selected, "in:", p.grants(false))
	keep(edit.Transit, "mesh:", p.grants(true))
	raw, _ := json.Marshal(ids)
	return string(raw)
}

func (db *DB) InterfaceSelection(ctx context.Context, available map[string]bool, edit *domain.NetworkInterfaces) (domain.NetworkInterfaces, error) {
	var state domain.NetworkInterfaces
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return state, err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	policy, err := readInterfaces(ctx, tx)
	if err != nil {
		return state, err
	}
	state = policy.NetworkInterfaces
	values := policy.values
	data, _ := json.Marshal(values)
	hash := sha256.Sum256(data)
	state.Revision = hex.EncodeToString(hash[:])
	for key, active := range available {
		if active {
			state.Available = append(state.Available, key)
		}
	}
	slices.Sort(state.Available)
	if edit == nil {
		return state, nil
	}
	if edit.Revision != state.Revision {
		return state, errors.New("interface settings changed")
	}
	for _, key := range edit.Selected {
		if !available[key] && !slices.Contains(state.Selected, key) {
			return state, errors.New("interface unavailable")
		}
	}
	for _, key := range edit.Transit {
		if !slices.Contains(edit.Selected, key) || (!available[key] && !slices.Contains(state.Transit, key)) {
			return state, errors.New("invalid transit grant")
		}
	}
	values[listenerIDs] = policy.nextIDs(edit)
	values["bootstrap_enabled"] = "0"
	if len(edit.Selected) > 0 {
		values["bootstrap_enabled"] = "1"
	}
	for key, items := range map[string][]string{"bootstrap_grants_v1": edit.Selected, "mesh_transit": edit.Transit} {
		list := append([]string{}, items...)
		slices.Sort(list)
		raw, _ := json.Marshal(slices.Compact(list))
		values[key] = string(raw)
	}
	for key, value := range values {
		_, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime VALUES(?,?,0)", key, value)
		if err != nil {
			return state, err
		}
	}
	return domain.NetworkInterfaces{}, tx.Commit()
}

// NeedsNetworkSelection distinguishes an explicit client-only choice from
// interrupted first run. Never infer consent from an available interface.
func (db *DB) NeedsNetworkSelection(ctx context.Context) (bool, error) {
	var pending bool
	err := db.sql.QueryRowContext(ctx, "SELECT NOT EXISTS(SELECT 1 FROM local_runtime WHERE key IN ('bootstrap_enabled','bootstrap_grants_v1','mesh_transit'))").Scan(&pending)
	return pending, err
}
