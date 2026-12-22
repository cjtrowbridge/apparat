// Copy registered components only from authenticated active LAN workers.
// The destination controls admission, disk, resumable staging and Ollama import.
package app

import (
	"context"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/modelstore"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (p *inferencePool) initStore() {
	if p.runtime != nil && p.runtime.config.CacheDir != "" {
		sources := []string{os.Getenv("APPARAT_OLLAMA_BLOBS")}
		if sources[0] == "" {
			sources = []string{filepath.Join("/run/apparat-models", strconv.Itoa(os.Getuid()), "blobs")}
			dir := os.Getenv("OLLAMA_MODELS")
			if dir == "" {
				sources = append(sources, "/usr/share/ollama/.ollama/models/blobs")
				home, err := os.UserHomeDir()
				if err == nil {
					dir = filepath.Join(home, ".ollama", "models")
				}
			}
			if filepath.IsAbs(dir) {
				sources = append(sources, filepath.Join(dir, "blobs"))
			}
		}
		p.setup.store = modelstore.New(p.runtime.config.CacheDir, sources...)
	}
}

func (p *inferencePool) modelStatus(status *domain.InferenceStatus) {
	status.EnableInstaller()
	status.Setups = p.setup.snapshot()
	if p.setup.store != nil {
		status.PeerInstall = true
		status.VersionedCopies = true
		status.RepairTextCopy = true
		installedTags := map[string]string{}
		for _, m := range p.inventory.Snapshot().Models {
			installedTags[domain.CatalogTag(m.Name)] = m.Digest
		}
		for tag, r := range status.Setups {
			if r.Phase == "Ready" && r.Manifest != "" && r.Digest != "" && r.Digest == installedTags[tag] && modelstore.Key(tag, r.Manifest) != "" {
				installedTags[tag] = r.Manifest
			}
		}
		status.Offers, status.OfferVersions, status.CheckingPackages = p.setup.store.Select(installedTags)
	}
}

func localLink(addr string) bool {
	remote, err := netip.ParseAddrPort(addr)
	if err != nil {
		return false
	}
	ip := remote.Addr()
	if ip.IsLoopback() {
		return true
	}
	if !ip.IsPrivate() {
		return false
	}
	links, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, link := range links {
		if link.Flags&net.FlagUp == 0 || link.Flags&net.FlagPointToPoint != 0 || strings.HasPrefix(link.Name, "tailscale") || strings.HasPrefix(link.Name, "wg") || strings.HasPrefix(link.Name, "tun") {
			continue
		}
		addrs, _ := link.Addrs()
		for _, a := range addrs {
			prefix, e := netip.ParsePrefix(a.String())
			if e == nil && prefix.Contains(ip) {
				return true
			}
		}
	}
	return false
}

func (p *inferencePool) modelPeer(id string) domain.InferencePeer {
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, peer := range p.roster.Peers {
		if peer.ID == id && peer.ID != p.self {
			return peer
		}
	}
	return domain.InferencePeer{}
}

func (p *inferencePool) serveModelPeer(_ context.Context, caller string, q domain.InferenceCommand) (v domain.InferenceReply, err error) {
	if q.Operation == "model-progress" {
		v.Status.Setups = p.setup.snapshot()
		return v, nil
	}
	if p.setup.store == nil || !localLink(p.modelPeer(caller).Address) || domain.ApprovedModel(q.Model.Name, q.Pool) == 0 {
		return v, httpapi.ErrDenied
	}
	if q.Operation == "model-manifest" {
		key := modelstore.Key(q.Model.Name, q.Variant)
		if key == "" || p.setup.store.Offers()[key] <= 0 {
			return v, httpapi.ErrDenied
		}
		return v, nil
	}
	v.Block, err = p.setup.store.Read(modelstore.Key(q.Model.Name, q.Variant), q.Blob, q.Offset)
	return v, err
}

func (p *inferencePool) copyModel(ctx context.Context, a persistence.Access, q domain.InferenceCommand, port int, result *domain.ModelSetup, progress func(string)) string {
	peer := p.modelPeer(q.Source)
	if !localLink(peer.Address) || p.setup.store == nil {
		return "LAN source unavailable"
	}
	// Do not inherit the chat mesh fallback. A peer order cannot start a WAN pull.
	client, err := httpapi.NewInferenceClient(peer, p.keys)
	if err != nil {
		return "Source authentication failed"
	}
	defer client.Close()
	allowed := func() bool {
		return ctx.Err() == nil && p.modelPeer(q.Source) == peer && p.setupAllowed(ctx, a)
	}
	key := modelstore.Key(q.Model.Name, q.Variant)
	if q.Registry {
		blocked, e := p.db.WorkerTrafficPaused(ctx, p.self, peer.ID)
		if e != nil || blocked || !allowed() {
			return "Source unavailable"
		}
		_, e = client.RegistryRead(ctx, key, modelstore.Layer{}, 0)
		if e != nil {
			return "Manifest unavailable"
		}
	}
	fetch := func(ctx context.Context, l modelstore.Layer, offset int64) ([]byte, error) {
		req := domain.InferenceCommand{Operation: "model-block", Variant: q.Variant, Model: q.Model, Pool: q.Pool, Blob: l.Digest, Offset: offset}
		for retry := 0; retry < 3; retry++ {
			blocked, e := p.db.WorkerTrafficPaused(ctx, p.self, peer.ID)
			if e != nil || blocked || !allowed() || !localLink(peer.Address) {
				return nil, httpapi.ErrDenied
			}
			var reply domain.InferenceReply
			if q.Registry {
				reply.Block, e = client.RegistryRead(ctx, key, l, offset)
			} else {
				reply, e = client.Call(ctx, req)
			}
			if e == nil {
				return reply.Block, nil
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(retry+1) * 250 * time.Millisecond):
			}
		}
		return nil, modelstore.ErrUnavailable
	}
	last := time.Time{}
	progress("Copying")
	received := p.setup.store.Missing(key)
	err = p.setup.store.Receive(ctx, key, fetch, func(done, total int64) {
		result.Completed = done
		result.Total = total
		if time.Since(last) > 500*time.Millisecond || done == total {
			progress("Copying")
			last = time.Now()
		}
	})
	if err == modelstore.ErrSpace {
		return "Insufficient disk"
	}
	if err == modelstore.ErrReservation {
		return "Cannot reserve staging space"
	}
	if err != nil {
		return "Copy failed"
	}
	progress("Importing")
	admit := func() bool {
		v, e := p.inventory.RefreshForSetup(ctx)
		return e == nil && v.Port == port && matchesCopyTarget(installed(v, q.Model.Name), q.Model) && allowed()
	}
	err = p.setup.store.Import(ctx, port, key, admit)
	switch err {
	case nil:
	case modelstore.ErrBlobImport:
		return "Import failed · blob"
	case modelstore.ErrCreate:
		return "Import failed · create"
	case modelstore.ErrAdmission:
		return "Import failed · access or inventory"
	default:
		return "Import failed · metadata"
	}
	p.setup.store.ReleaseStaging(ctx, key, received)
	return ""
}

func (p *inferencePool) scanModels(ctx context.Context) {
	for p.setup.store != nil && ctx.Err() == nil {
		p.setup.store.ScanOffers(ctx, p.observer.pulse)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute):
		}
	}
}

func (p *inferencePool) followTransfers(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	seen := map[string]int64{}
	for p.setup.store != nil && ctx.Err() == nil {
		p.mu.RLock()
		roster := p.roster
		p.mu.RUnlock()
		for _, peer := range roster.Peers {
			if peer.ID == p.self || ctx.Err() != nil {
				continue
			}
			client, err := p.peerClient(peer)
			if err != nil {
				continue
			}
			v, err := client.Call(ctx, domain.InferenceCommand{Operation: "model-progress"})
			if err == nil && p.modelPeer(peer.ID) == peer {
				for tag, state := range v.Status.Setups {
					key := roster.Cluster + "/" + peer.ID + "/" + tag
					if state.Revision > seen[key] && p.db.SaveTransferReplica(ctx, roster.Cluster, peer.ID, tag, state) == nil && domain.ApprovedModel(tag, "decision-generation")+domain.ApprovedModel(tag, "text-generation") > 0 {
						seen[key] = state.Revision
					}
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
