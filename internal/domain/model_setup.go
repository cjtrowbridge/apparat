// Defines ordered recommendations and admission for worker-initiated downloads.
// Disk estimates include headroom and are admission thresholds, not transfer sizes.
package domain

import (
	"errors"
	"slices"
	"strings"
)

type ModelSetup struct {
	Source, Manifest           string
	Completed, Total, Revision int64
	ID, Phase, Digest, Version string
	Port                       int
}
type RegistryEntry struct {
	Tag, Kind   string
	DiskGiB     uint64
	Recommended bool
}

const Clef2Tag = "hf.co/ggml-org/Clef-2-GGUF:Q4_K_M"

func ModelCatalog() []RegistryEntry {
	return []RegistryEntry{
		{"qwen4:35b-a3b-q4_K_M", "text-generation", 42, true},
		{"qwen3.8:27b", "text-generation", 24, true},
		{"qwen3.5:4b", "text-generation", 5, true},
		{"laya:latest", "decision-generation", 2, true},
		{"clef:latest", "decision-generation", 24, true},
		{"nemotron-3.5-decision:latest", "decision-generation", 32, true},
		{Clef2Tag, "decision-generation", 40, true},
		// Keep previously approved variants available when another host reports them.
		{"qwen3.8:27b-mtp-q4_K_M", "text-generation", 20, false},
		{"qwen3.8:27b-mtp-q8_0", "text-generation", 32, false},
		{"qwen3.6:35b-a3b-mtp-q8_0", "text-generation", 42, false},
		{"qwen3.8-flash-next:125b-a6b-q4_K_M", "text-generation", 125, false},
	}
}

func RecommendedModels(kind string) []string {
	var tags []string
	for _, entry := range ModelCatalog() {
		if entry.Kind == kind && entry.Recommended {
			tags = append(tags, entry.Tag)
		}
	}
	return tags
}

func ApprovedModel(name, kind string) uint64 {
	for _, entry := range ModelCatalog() {
		if entry.Tag == name && entry.Kind == kind {
			return entry.DiskGiB
		}
	}
	return 0
}

// Older installers know the original catalog only. Never trust a worker to
// extend the client's allowlist by advertising an arbitrary registry path.
func (s InferenceStatus) CanInstall(tag, kind string) bool {
	if !s.Installer || ApprovedModel(tag, kind) == 0 {
		return false
	}
	if s.InstallerTags == nil {
		return tag != Clef2Tag
	}
	return slices.Contains(s.InstallerTags, tag)
}

// Normalize case only for inventory comparisons. Pull admission stays exact.
func CatalogTag(name string) string {
	for _, entry := range ModelCatalog() {
		if strings.EqualFold(entry.Tag, name) {
			return entry.Tag
		}
	}
	return name
}

func (m InventoryModel) SupportsText() bool {
	return m.Text && !m.Decision && ApprovedModel(CatalogTag(m.Name), "decision-generation") == 0
}

func (s *InferenceStatus) EnableInstaller() {
	s.Installer = true
	s.InstallerTags = nil
	for _, entry := range ModelCatalog() {
		s.InstallerTags = append(s.InstallerTags, entry.Tag)
	}
}

func (v ModelSetup) Active() bool {
	switch v.Phase {
	case "Queued", "Downloading", "Copying", "Importing", "Verifying":
		return true
	}
	return false
}

// Do not surface transport strings or provider payloads to another session.
var ErrSetupBusy = errors.New("worker busy · wait for current setup")
var ErrSetupChanged = errors.New("setup changed · refresh")
var ErrSetupDenied = errors.New("check worker admin access")
var ErrSetupUnavailable = errors.New("no confirmation · check connection and refresh")

func ModelError(label string) error {
	for _, e := range []error{ErrSetupBusy, ErrSetupChanged, ErrSetupDenied} {
		if label == e.Error() {
			return e
		}
	}
	return ErrSetupUnavailable
}

func ModelErrorLabel(err error) string {
	for _, e := range []error{ErrSetupBusy, ErrSetupChanged, ErrSetupDenied} {
		if errors.Is(err, e) {
			return e.Error()
		}
	}
	return ErrSetupUnavailable.Error()
}

// Only the failed import itself can be retried in place. The receiver checks
// the manifest and current provider digest again before writing the tag.
func (v ModelSetup) RetryTextCopy(ref ModelRef, kind string) bool {
	return kind == "text-generation" && (v.Phase == "Runner check failed" || strings.HasPrefix(v.Phase, "Import failed")) && v.Source != "" && v.Manifest != "" && ref.Digest != "" && v.Digest == ref.Digest && ApprovedModel(ref.Name, kind) > 0
}

// SetupOrderID binds a retry to the destination's last observed attempt.
// Keep the v1 input independent of unrelated inference command fields.
func (q InferenceCommand) SetupOrderID(cluster, previous string) string {
	return "setup-v1-" + InferenceDigest([]any{cluster, previous, q.Operation, q.Pool, q.Model, q.Source, q.Variant, q.Registry})
}

// Legacy callers send opaque IDs. Versioned orders require the displayed
// predecessor unless the worker has already admitted this exact operation.
func (q InferenceCommand) MatchesSetupOrder(cluster, previous string) bool {
	return !strings.HasPrefix(q.ID, "setup-v1-") || q.ID == q.SetupOrderID(cluster, previous)
}

// LastSeenTransfer excludes readiness, which needs current inventory.
func (v ModelSetup) LastSeenTransfer() bool {
	return v.Active() || v.Phase == "Interrupted" || v.Phase == "Cancelled"
}
