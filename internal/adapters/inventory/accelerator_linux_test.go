//go:build linux

// Reproduces the V100 worker's PCI devices, DRM cards and connector symlinks.
// Checks driverless PCI inventory, virtual-only hosts and NVIDIA VRAM enrichment.
package inventory

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestKVMGPUInventory(t *testing.T) {
	sys := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	drm := filepath.Join(sys, "class/drm")
	must(os.MkdirAll(drm, 0755))
	add := func(bus, card, vendor, id string) string {
		dev := filepath.Join(sys, "bus/pci/devices", bus)
		node := filepath.Join(dev, "drm", card)
		must(os.MkdirAll(node, 0755))
		for field, value := range map[string]string{"class": "0x030000", "vendor": vendor, "device": id} {
			must(os.WriteFile(filepath.Join(dev, field), []byte(value+"\n"), 0644))
		}
		must(os.Symlink(dev, filepath.Join(node, "device")))
		must(os.Symlink(node, filepath.Join(drm, card)))
		return node
	}
	display := add("0000:00:01.0", "card0", "0x1234", "0x1111")
	connector := filepath.Join(display, "card0-Virtual-1")
	must(os.Mkdir(connector, 0755))
	must(os.Symlink(display, filepath.Join(connector, "device")))
	must(os.Symlink(connector, filepath.Join(drm, "card0-Virtual-1")))
	var r domain.NodeResources
	readSysfsGPUs(sys, &r, nil)
	if len(r.GPUs) != 0 {
		t.Fatal("virtual console counted", r.GPUs)
	}
	add("0000:01:00.0", "card1", "0x10de", "0x1db6")
	buses := readSysfsGPUs(sys, &r, nil)
	if len(r.GPUs) != 1 || r.GPUs[0].Name != "card1" {
		t.Fatal("PCI/DRM inventory", r.GPUs)
	}
	mergeNvidiaGPUs(&r, buses, "00000000:01:00.0, 0, 32768, 10, 32758")
	if len(r.GPUs) != 1 || r.GPUs[0].Total != 32<<30 {
		t.Fatal("V100 inventory", r.GPUs)
	}
}
