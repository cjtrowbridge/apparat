// Serve a deliberately bounded pull-only registry over the worker TLS port.
// Resolve every request from the local catalog and reauthorize each range.
package httpapi

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/adapters/modelstore"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

const registryPrefix = "/v2/apparat/"
const manifestType = "application/vnd.docker.distribution.manifest.v2+json"

func registryCommand(id string) domain.InferenceCommand {
	for _, item := range domain.ModelCatalog() {
		variant := id
		if modelstore.Lookup(item.Tag).Digest == id {
			variant = ""
		}
		key := modelstore.Key(item.Tag, variant)
		if key != "" && len(id) == 64 && modelstore.Lookup(key).Digest == id {
			return domain.InferenceCommand{Operation: "model-manifest", Pool: item.Kind, Model: domain.ModelRef{Name: item.Tag}, Variant: variant}
		}
	}
	return domain.InferenceCommand{}
}

func rangeValue(start, end int64) string {
	return fmt.Sprintf("bytes=%d-%d", start, end)
}

func (a *workerAuth) modelRegistry(w http.ResponseWriter, r *http.Request) {
	if a.inference == nil || r.TLS == nil || len(r.TLS.PeerCertificates) != 2 {
		w.WriteHeader(403)
		return
	}
	pub, ok := r.TLS.PeerCertificates[1].PublicKey.(ed25519.PublicKey)
	if !ok || verifyPeerChain(*r.TLS, identity.Fingerprint(pub), x509.ExtKeyUsageClientAuth) != nil {
		w.WriteHeader(403)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(405)
		return
	}
	id, path, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, registryPrefix), "/")
	q := registryCommand(id)
	if q.Operation == "" {
		w.WriteHeader(404)
		return
	}
	key := modelstore.Key(q.Model.Name, q.Variant)
	var total, end int64
	if path != "manifests/latest" {
		for _, layer := range modelstore.Lookup(key).Layers() {
			if path == "blobs/"+layer.Digest {
				total = layer.Size
				q.Blob = layer.Digest
			}
		}
		if total <= 0 {
			w.WriteHeader(404)
			return
		}
		if r.Method == "GET" {
			q.Operation = "model-block"
			val := r.Header.Get("Range")
			n, err := fmt.Sscanf(val, "bytes=%d-%d", &q.Offset, &end)
			if err != nil || n != 2 || q.Offset < 0 || q.Offset >= total || q.Offset%modelstore.Block != 0 || end != min(total, q.Offset+modelstore.Block)-1 || val != rangeValue(q.Offset, end) {
				w.WriteHeader(416)
				return
			}
		}
	}
	reply, err := a.inference.InferencePeer(r.Context(), identity.Fingerprint(pub), q)
	if err != nil {
		w.WriteHeader(403)
		return
	}
	status := 200
	body := reply.Block
	if q.Blob == "" {
		body = modelstore.Manifest(key)
		total = int64(len(body))
		w.Header().Set("Content-Type", manifestType)
		w.Header().Set("Docker-Content-Digest", fmt.Sprintf("sha256:%x", sha256.Sum256(body)))
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Docker-Content-Digest", q.Blob)
		w.Header().Set("Accept-Ranges", "bytes")
		if r.Method == "GET" {
			if int64(len(body)) != end-q.Offset+1 {
				w.WriteHeader(409)
				return
			}
			status = 206
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", q.Offset, end, total))
			total = int64(len(body))
		}
	}
	w.Header().Set("Content-Length", strconv.FormatInt(total, 10))
	w.WriteHeader(status)
	if r.Method == "GET" {
		_, _ = w.Write(body)
	}
}

// RegistryRead checks the locally pinned manifest before transfer. Each blob
// is still hashed in its entirety by the receiver before import.
func (c *InferenceClient) RegistryRead(ctx context.Context, key string, layer modelstore.Layer, offset int64) ([]byte, error) {
	base := strings.TrimSuffix(c.address, "/v1/inference/peer") + registryPrefix + modelstore.Lookup(key).Digest + "/"
	path := "manifests/latest"
	expected := modelstore.Manifest(key)
	size := int64(len(expected))
	status := 200
	if layer.Digest != "" {
		path = "blobs/" + layer.Digest
		status = 206
		size = min(layer.Size-offset, modelstore.Block)
	}
	if size <= 0 || size > modelstore.Block {
		return nil, modelstore.ErrUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, "GET", base+path, nil)
	if err != nil {
		return nil, err
	}
	if status == 206 {
		req.Header.Set("Range", rangeValue(offset, offset+size-1))
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != status || resp.ContentLength != size {
		return nil, modelstore.ErrUnavailable
	}
	if status == 206 && (resp.Header.Get("Docker-Content-Digest") != layer.Digest || resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", offset, offset+size-1, layer.Size)) {
		return nil, modelstore.ErrUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, size+1))
	if err != nil || int64(len(data)) != size || status == 200 && !bytes.Equal(data, expected) {
		return nil, modelstore.ErrUnavailable
	}
	return data, nil
}
