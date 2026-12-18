// Identifies a chat model independently of the worker chosen to serve a turn.
// Older workers without digest metadata retain a worker-qualified identity.
package domain

import (
	"errors"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
)

type ModelRef struct {
	Provider string `json:"provider" yaml:"provider"`
	Name     string `json:"name" yaml:"name"`
	Digest   string `json:"digest,omitempty" yaml:"digest,omitempty"`
	Worker   string `json:"worker,omitempty" yaml:"worker,omitempty"`
}

func (m ModelRef) Valid() bool {
	if m.Provider == "" || m.Name == "" {
		return false
	}
	for _, s := range []string{m.Provider, m.Name, m.Digest, m.Worker} {
		if len(s) > 256 || strings.TrimSpace(s) != s || strings.IndexFunc(s, unicode.IsControl) >= 0 {
			return false
		}
	}
	return true
}

// MatchRank orders exact, digest-only and tag-only matches. Zero means incompatible.
func (m ModelRef) MatchRank(candidate ModelRef) int {
	if m.Provider != candidate.Provider || m.Provider == "" || candidate.Name == "" {
		return 0
	}
	sameTag := m.Name == candidate.Name
	if m.Digest != "" && m.Digest == candidate.Digest {
		if sameTag {
			return 3
		}
		return 2
	}
	if sameTag {
		return 1
	}
	return 0
}

var ErrModelConflict = errors.New("the default changed on another device; review the new default and retry")

type ModelOffering struct {
	ChatDisabled     bool `json:",omitempty"`
	Worker           string
	Host             string
	Fresh            bool
	ContextTokens    int              `json:",omitempty"`
	MaxContextTokens int              `json:",omitempty"`
	Thinking         *ThinkingOptions `json:",omitempty"`
}

type ModelOption struct {
	Offerings     []ModelOffering `json:",omitempty"`
	ContextTokens int             `json:",omitempty"`
	Model         ModelRef
	Nodes         []string
	Fresh         bool
}
type ModelDefault struct {
	ContextSize int    `json:",omitempty" yaml:",omitempty"`
	Proof       string `json:",omitempty"`
	Model       ModelRef
	Revision    int64
	Operation   string
}
type ModelSettings struct {
	CanDefaultContext bool `json:",omitempty"`
	CanDefault        bool
	Default           ModelDefault
	Session           ModelRef
}
type ModelEdit struct {
	ContextSize      *int   `json:",omitempty"`
	Proof            string `json:",omitempty"`
	Project, Session string
	Model            ModelRef
	Default          bool
	Expected         ModelDefault
	Operation        string
}

func ChatModelCatalog(local WorkerInventory, device PoolDevice, peers []ClusterDevice, now time.Time) []ModelOption {
	groups := map[ModelRef]ModelOption{}
	add := func(v WorkerInventory, id, host string, disabled bool) {
		fresh := v.HasText(now)
		if !fresh && (v.LastContact <= 0 || !v.ReportedText()) {
			return
		}
		for _, m := range v.Models {
			if !m.Text || m.Decision {
				continue
			}
			ref := ModelRef{Provider: "ollama", Name: m.Name, Digest: m.Digest}
			if ref.Digest == "" {
				ref.Worker = id
			}
			if !ref.Valid() {
				continue
			}
			option := groups[ref]
			option.Model = ref
			option.Offerings = append(option.Offerings, ModelOffering{ChatDisabled: disabled, Worker: id, Host: host, Fresh: fresh, ContextTokens: m.ContextTokens, MaxContextTokens: m.MaxContextTokens, Thinking: m.Thinking})
			if fresh && m.ContextTokens > 0 && (option.ContextTokens == 0 || m.ContextTokens < option.ContextTokens) {
				option.ContextTokens = m.ContextTokens
			}
			option.Fresh = option.Fresh || fresh
			nodes := option.Nodes
			found := false
			for _, n := range nodes {
				if n == host {
					found = true
					break
				}
			}
			if !found {
				option.Nodes = append(nodes, host)
			}
			groups[ref] = option
		}
	}
	add(local, device.ID, device.DisplayName(""), false)
	for _, p := range peers {
		if p.Inventory != nil {
			disabled := slices.ContainsFunc(p.Roster, func(d PoolDevice) bool {
				return d.Worker && d.ID == p.Fingerprint && slices.Contains(d.DisabledPools, "Chat Pool")
			})
			add(*p.Inventory, p.Fingerprint, p.Host, disabled)
		}
	}
	var result []ModelOption
	for _, option := range groups {
		sort.Slice(option.Offerings, func(i, j int) bool {
			a, b := option.Offerings[i], option.Offerings[j]
			if a.Host != b.Host {
				return a.Host < b.Host
			}
			return a.Worker < b.Worker
		})
		sort.Strings(option.Nodes)
		result = append(result, option)
	}
	SortChatModels(result)
	return result
}

func SortChatModels(result []ModelOption) {
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i].Model, result[j].Model
		left, right := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if left != right {
			return left < right
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Provider != b.Provider {
			return a.Provider < b.Provider
		}
		if a.Digest != b.Digest {
			return a.Digest < b.Digest
		}
		return a.Worker < b.Worker
	})
}

// ResolveGlobalModel upgrades an old selection only when fresh inventory identifies one version.
func ResolveGlobalModel(saved ModelRef, options []ModelOption) ModelRef {
	if !saved.Valid() || saved.Digest != "" {
		return saved
	}
	var match ModelRef
	for _, o := range options {
		m := o.Model
		if !o.Fresh || m.Digest == "" || m.Provider != saved.Provider || m.Name != saved.Name {
			continue
		}
		if match.Valid() && match != m {
			return saved
		}
		match = m
	}
	if match.Valid() {
		return match
	}
	return saved
}

// NextDefault preserves the other setting when changing a scoped default.
func (e ModelEdit) NextDefault() ModelDefault {
	d := e.Expected
	if e.ContextSize != nil {
		d.ContextSize = *e.ContextSize
	} else {
		d.Model = e.Model
	}
	d.Revision++
	d.Operation, d.Proof = e.Operation, e.Proof
	return d
}
