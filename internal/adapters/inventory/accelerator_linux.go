//go:build linux

// Estimates AMD FP32 throughput using the reported CU count and maximum clock.
// Matches KFD and DRM by render minor so multiple adapters are counted independently.
package inventory

import (
	"context"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func amdComputeRates() map[string]float64 {
	rates := map[string]float64{}
	nodes, _ := filepath.Glob("/sys/class/kfd/kfd/topology/nodes/*/properties")
	for _, path := range nodes {
		b, _ := os.ReadFile(path)
		fields := map[string]uint64{}
		for _, line := range strings.Split(string(b), "\n") {
			k, v, _ := strings.Cut(line, " ")
			fields[k], _ = number(v)
		}
		simds := fields["simd_per_cu"]
		if simds == 0 || fields["vendor_id"] != 0x1002 {
			continue
		}
		cus := fields["simd_count"] / simds
		// One 64-lane FMA per CU; omit optional dual-issue uplift.
		rate := float64(cus) * 64 * 2 * float64(fields["max_engine_clk_fcompute"]) * 1e6
		rates["renderD"+strconv.FormatUint(fields["drm_render_minor"], 10)] = rate
	}
	return rates
}

func drmFP32(device string, rates map[string]float64) float64 {
	renders, _ := filepath.Glob(filepath.Join(device, "drm", "renderD*"))
	for _, r := range renders {
		v := rates[filepath.Base(r)]
		if v > 0 {
			return v
		}
	}
	id := func(field string) string {
		b, _ := os.ReadFile(filepath.Join(device, field))
		return strings.TrimSpace(string(b))
	}
	if id("vendor") == "0x1002" && id("device") == "0x6798" && id("subsystem_vendor") == "0x106b" {
		switch id("subsystem_device") {
		case "0x0127", "0x0128":
			return 3.5e12
		}
	}
	return 0
}

// Exclude display-only virtualization and console hardware from accelerator inventory.
func displayOnly(device string) bool {
	driver, _ := os.Readlink(filepath.Join(device, "driver"))
	switch filepath.Base(driver) {
	case "bochs-drm", "qxl", "cirrus-qemu", "virtio_gpu", "vmwgfx", "vboxvideo", "vkms", "simple-framebuffer", "hyperv_drm", "ast", "mgag200":
		return true
	}
	vendor, _ := os.ReadFile(filepath.Join(device, "vendor"))
	id, _ := os.ReadFile(filepath.Join(device, "device"))
	switch strings.TrimSpace(string(vendor)) + ":" + strings.TrimSpace(string(id)) {
	case "0x1234:0x1111", "0x1af4:0x1050", "0x1b36:0x0100", "0x15ad:0x0405", "0x80ee:0xbeef", "0x1013:0x00b8", "0x1a03:0x2000":
		return true
	}
	return false
}

func drmCard(name string) bool {
	suffix, found := strings.CutPrefix(name, "card")
	return found && suffix != "" && strings.Trim(suffix, "0123456789") == ""
}

func readGPUs(ctx context.Context, r *domain.NodeResources) {
	byBus := readSysfsGPUs("/sys", r, amdComputeRates())
	gpuCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	output, err := exec.CommandContext(gpuCtx, "nvidia-smi", "--query-gpu=pci.bus_id,index,memory.total,memory.used,memory.free", "--format=csv,noheader,nounits").Output()
	if err == nil {
		mergeNvidiaGPUs(r, byBus, string(output))
	}
}

func readSysfsGPUs(sys string, r *domain.NodeResources, rates map[string]float64) map[string]int {
	paths, _ := filepath.Glob(filepath.Join(sys, "bus/pci/devices/*"))
	byBus := map[string]int{}
	for _, device := range paths {
		class, _ := os.ReadFile(filepath.Join(device, "class"))
		if !strings.HasPrefix(string(class), "0x03") || displayOnly(device) {
			continue
		}
		bus := filepath.Base(device)
		name := "GPU " + bus
		cards, _ := filepath.Glob(filepath.Join(device, "drm", "card[0-9]*"))
		for _, card := range cards {
			if drmCard(filepath.Base(card)) {
				name = filepath.Base(card)
				break
			}
		}
		capacity := domain.Capacity{Name: name}
		total, _ := os.ReadFile(filepath.Join(device, "mem_info_vram_total"))
		used, _ := os.ReadFile(filepath.Join(device, "mem_info_vram_used"))
		capacity.Total, _ = number(string(total))
		usedBytes, ok := number(string(used))
		if ok && usedBytes <= capacity.Total {
			capacity.Used = usedBytes
			capacity.Available = capacity.Total - usedBytes
		}
		rate := drmFP32(device, rates)
		if rate > 0 {
			r.GPUFP32PerSecond += rate
			r.GPUComputeReports++
		}
		byBus[bus] = len(r.GPUs)
		r.GPUs = append(r.GPUs, capacity)
	}
	drm, _ := filepath.Glob(filepath.Join(sys, "class/drm/card[0-9]*/device"))
	for _, path := range drm {
		card := filepath.Base(filepath.Dir(path))
		if !drmCard(card) {
			continue
		}
		device, err := filepath.EvalSymlinks(path)
		if err != nil {
			continue
		}
		bus := filepath.Base(device)
		_, known := byBus[bus]
		if known || displayOnly(device) {
			continue
		}
		renders, _ := filepath.Glob(filepath.Join(device, "drm/renderD[0-9]*"))
		if len(renders) == 0 {
			continue
		}
		byBus[bus] = len(r.GPUs)
		r.GPUs = append(r.GPUs, domain.Capacity{Name: card})
	}
	return byBus
}

func mergeNvidiaGPUs(r *domain.NodeResources, byBus map[string]int, output string) {
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		f := strings.Split(line, ",")
		if len(f) != 5 {
			continue
		}
		bus := strings.ToLower(strings.TrimSpace(f[0]))
		if len(bus) == 16 && strings.HasPrefix(bus, "0000") {
			bus = bus[4:]
		}
		idx, ok := number(f[1])
		if !ok {
			continue
		}
		g := domain.Capacity{Name: fmt.Sprintf("NVIDIA GPU %d", idx)}
		t, tok := number(f[2])
		u, uok := number(f[3])
		a, aok := number(f[4])
		if tok && uok && aok && u <= t && a <= t {
			g.Total = t << 20
			g.Used = u << 20
			g.Available = a << 20
		}
		i, exists := byBus[bus]
		if exists {
			if g.Total > 0 || r.GPUs[i].Total == 0 {
				r.GPUs[i] = g
			}
		} else {
			byBus[bus] = len(r.GPUs)
			r.GPUs = append(r.GPUs, g)
		}
	}
}
