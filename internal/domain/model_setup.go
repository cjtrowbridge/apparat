// Defines the shared allowlist for worker-initiated local registry downloads.
// Disk estimates include headroom and are admission thresholds, not transfer sizes.
package domain

type ModelSetup struct {
	ID, Phase, Digest, Version string
	Port                       int
}
type RegistryEntry struct {
	Tag, Kind string
	DiskGiB   uint64
}

func ModelCatalog() []RegistryEntry {
	return []RegistryEntry{
		{"laya:latest", "decision-generation", 2},
		{"clef:latest", "decision-generation", 24},
		{"nemotron-3.5-decision:latest", "decision-generation", 32},
		{"qwen3.8:27b-mtp-q4_K_M", "text-generation", 20},
		{"qwen3.8:27b-mtp-q8_0", "text-generation", 32},
		{"qwen3.6:35b-a3b-mtp-q8_0", "text-generation", 42},
		{"qwen3.8-flash-next:125b-a6b-q4_K_M", "text-generation", 125},
		{"qwen3.5:4b", "text-generation", 5},
		{"qwen3.8:27b", "text-generation", 24},
		{"qwen4:35b-a3b-q4_K_M", "text-generation", 42},
	}
}
func ApprovedModel(name, kind string) uint64 {
	for _, entry := range ModelCatalog() {
		if entry.Tag == name && entry.Kind == kind {
			return entry.DiskGiB
		}
	}
	return 0
}
