// Install a pinned package using only the destination's loopback Ollama.
// No registry pull, URL, tag substitution or arbitrary Modelfile is accepted.
package modelstore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

func localClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Minute, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

var ErrBlobImport = errors.New("local blob import failed")
var ErrCreate = errors.New("local model creation failed")
var ErrAdmission = errors.New("local installation changed")

func (s *Store) upload(ctx context.Context, base string, l Layer) error {
	f, err := s.open(l)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()
	url := base + "/blobs/" + l.Digest
	// A provider-backed file was already checked against the package pin.
	// HEAD only checks presence. Never replace hashing with a HEAD result.
	if filepath.Dir(f.Name()) != s.cache {
		probe, e := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
		if e != nil {
			return e
		}
		present, e := localClient().Do(probe)
		if e != nil {
			return e
		}
		_ = present.Body.Close()
		if present.StatusCode == http.StatusOK {
			return nil
		}
		if present.StatusCode != http.StatusNotFound {
			return ErrUnavailable
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, f)
	if err != nil {
		return err
	}
	req.ContentLength = l.Size
	resp, err := localClient().Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return ErrUnavailable
	}
	return nil
}

func (s *Store) metadata(l Layer) ([]byte, error) {
	if l.Size > 65536 {
		return nil, ErrUnavailable
	}
	f, err := s.open(l)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	return io.ReadAll(io.LimitReader(f, 65536))
}

func (s *Store) Import(ctx context.Context, port int, tag string, admit func() bool) error {
	p := Lookup(tag)
	files := map[string]string{}
	name, _, _ := strings.Cut(tag, "@")
	body := map[string]any{"model": name, "files": files, "stream": false}
	// These names control both prompt formatting and extraction of thinking.
	// Read only the pinned config and never forward unrelated config fields.
	config, err := s.metadata(p.Manifest.Config)
	var format struct{ Renderer, Parser string }
	if err != nil || json.Unmarshal(config, &format) != nil {
		return ErrUnavailable
	}
	if format.Renderer != "" {
		body["renderer"] = format.Renderer
	}
	if format.Parser != "" {
		body["parser"] = format.Parser
	}
	var licenses []string
	base := fmt.Sprintf("http://127.0.0.1:%d/api", port)
	for _, l := range p.Manifest.Layers {
		if ctx.Err() != nil || !admit() {
			return ErrAdmission
		}
		kind := strings.TrimPrefix(l.MediaType, "application/vnd.ollama.image.")
		if kind == "model" || kind == "projector" {
			err := s.upload(ctx, base, l)
			if err != nil {
				return ErrBlobImport
			}
			files[kind+".gguf"] = l.Digest
			continue
		}
		data, err := s.metadata(l)
		if err != nil {
			return err
		}
		switch kind {
		case "params":
			var params map[string]any
			err = json.Unmarshal(data, &params)
			if err != nil {
				return err
			}
			body["parameters"] = params
		case "license":
			licenses = append(licenses, string(data))
		case "template":
			body["template"] = string(data)
		default:
			return ErrUnavailable
		}
	}
	if files["model.gguf"] == "" || !admit() {
		return ErrAdmission
	}
	if len(licenses) > 0 {
		body["license"] = licenses
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/create", bytes.NewReader(raw))
	if err != nil {
		return ErrCreate
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := localClient().Do(req)
	if err != nil {
		return ErrCreate
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	var result struct{ Status string }
	err = json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&result)
	if err != nil || resp.StatusCode != 200 || result.Status != "success" {
		return ErrCreate
	}
	return nil
}
