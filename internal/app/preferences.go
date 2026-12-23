// Routes local GUI preferences and placement through the owning runtime.
// Desktop and Android share the same SQLite-backed preference commands.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"time"
)

func (n *Runtime) Preferences(ctx context.Context) (domain.Preferences, error) {
	return n.database.Preferences(ctx)
}
func (n *Runtime) SavePreferences(ctx context.Context, p domain.Preferences) error {
	return n.database.SavePreferences(ctx, p)
}
func (n *Runtime) WindowState(ctx context.Context) (domain.WindowState, error) {
	return n.database.WindowState(ctx)
}
func (n *Runtime) SaveWindowState(ctx context.Context, w domain.WindowState) error {
	err := n.database.SaveWindowState(ctx, w)
	if err == nil {
		n.windowEvents.notify()
	}
	return err
}

func (n *Runtime) SpeechModel(ctx context.Context) (string, error) {
	return n.database.SpeechModel(ctx)
}
func (n *Runtime) SetSpeechModel(ctx context.Context, id string) error {
	return n.database.SetSpeechModel(ctx, id)
}

// SaveSystemThinking sends an explicit Settings edit to a cluster policy authority.
// Standalone consoles keep the same default in their existing preference snapshot.
func (n *Runtime) SaveSystemThinking(ctx context.Context, level domain.ThinkingLevel) error {
	if !level.SystemChoice() {
		return errors.New("invalid default thinking level")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cluster, workers, err := n.modelCluster(ctx)
	if err != nil {
		return err
	}
	if len(workers) > 0 {
		err = errors.New("could not reach a cluster administrator's policy authority")
		for _, w := range workers {
			c, e := n.openSavedWorker(ctx, w)
			if e != nil || !c.Access.Admin {
				continue
			}
			v, e := c.Governance(ctx)
			if e != nil {
				continue
			}
			edit := identity.PolicyEdit{ID: commandID(), Kind: "thinking_default", Cluster: cluster, Base: v.Head.Revision, Epoch: &v.Epoch, Value: string(level)}
			if v.Authority == w.Fingerprint {
				_, err = c.ChangePolicy(ctx, n.Personal, n.Keys, edit, v.Head.Hash)
			} else if v.Authority == identity.Fingerprint(n.Keys.Public()) {
				err = c.ChangeThinkingPolicyAsAuthority(ctx, n.Personal, n.Keys, edit, v.Head.Hash)
			} else {
				continue
			}
			if err != nil {
				return err
			}
			_, err = c.Sync(ctx, n.database)
			if err != nil {
				return err
			}
			n.notifyInventory()
			break
		}
		if err != nil {
			return err
		}
	}
	p, err := n.database.Preferences(ctx)
	if err != nil {
		return err
	}
	p.Thinking = level
	return n.database.SavePreferences(ctx, p)
}

func (n *Runtime) CheckDisplayEdit(ctx context.Context, edit domain.DisplayEdit) error {
	return n.database.CheckDisplayEdit(ctx, edit)
}

func (n *Runtime) ChangeDisplay(ctx context.Context, edit domain.DisplayEdit) error {
	return n.database.ChangeDisplay(ctx, edit)
}

func (n *Runtime) ChangePersonalDisplay(ctx context.Context, edit domain.DisplayEdit) error {
	if n.DirectoryOwner() == "" {
		return domain.ErrUnavailable
	}
	return n.database.ChangePreferenceSnapshot(ctx, edit, true)
}
