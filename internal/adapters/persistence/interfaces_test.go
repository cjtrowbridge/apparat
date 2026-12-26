// Confirm that editing a different interface cannot broaden an older grant.
// No listener or operating system network configuration is involved.
package persistence

import (
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestInterfaceSelection(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, t.TempDir()+"/node.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	err = db.Migrate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	active := map[string]bool{"lan": true, "vpn": true}
	read := func() domain.NetworkInterfaces {
		v, e := db.InterfaceSelection(ctx, active, nil)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	save := func(v domain.NetworkInterfaces, want bool) {
		_, e := db.InterfaceSelection(ctx, active, &v)
		if (e == nil) != want {
			t.Fatal("unexpected selection result", e)
		}
	}
	pending, err := db.NeedsNetworkSelection(ctx)
	if !pending || err != nil {
		t.Fatal("missing first run")
	}
	old := read()
	old.Selected = []string{"lan"}
	save(old, true)
	save(old, false)
	v := read()
	v.Transit = []string{"vpn"}
	save(v, false)
	v.Selected = append(v.Selected, "vpn")
	delete(active, "vpn")
	save(v, false)
	active["vpn"] = true
	save(v, true)
	grants, err := db.TransitGrants(ctx)
	if err != nil || grants["lan"] || !grants["vpn"] {
		t.Fatal(grants, err)
	}
	id := func(mesh bool) string {
		t.Helper()
		ids, e := db.ListenerGrants(ctx, mesh)
		if e != nil || ids["vpn"] == "" {
			t.Fatal("missing active listener", e)
		}
		return ids["vpn"]
	}
	incoming, forwarding := id(false), id(true)
	stale := read()
	noTransit := read()
	noTransit.Transit = nil
	save(noTransit, true)
	renew := read()
	renew.Transit = []string{"vpn"}
	save(renew, true)
	save(stale, false)
	if id(false) != incoming || id(true) == forwarding {
		t.Fatal("replacing transit must preserve only the incoming listener")
	}
	delete(active, "lan")
	v = read()
	v.Transit = append(v.Transit, "lan")
	save(v, false)
	save(domain.NetworkInterfaces{Revision: v.Revision}, true)
	pending, err = db.NeedsNetworkSelection(ctx)
	if pending || err != nil {
		t.Fatal("forgot explicit client-only choice")
	}
	grants, err = db.TransitGrants(ctx)
	if err != nil || len(grants) != 0 {
		t.Fatal("revocation failed", err)
	}
}
