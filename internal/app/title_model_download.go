// Requests the selected title model from each authenticated inference node.
// The node pulls one registry model at a time through its configured loopback Ollama.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"io"
	"net/http"
	"time"
)

func (n *Runtime) requestTitleModel(ctx context.Context, c *httpapi.WorkerClient, v domain.WorkerInventory) {
	if !c.Access.Admin || v.Version == "" || v.Problem != "" {
		return
	}
	prefs, err := n.database.Preferences(ctx)
	if err != nil || !prefs.DownloadTitleModel {
		return
	}
	m := domain.ModelRef{Provider: "ollama", Name: prefs.TitleModel}
	if !v.OllamaModel(m).Valid() {
		_, _ = c.Inference(ctx, domain.InferenceCommand{Operation: "ensure-title-model", Model: m})
	}
}

func (p *inferencePool) runTitleDownloads(ctx context.Context) {
	var last string
	var retry time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case name := <-p.titleDownloads:
			if name == last && time.Now().Before(retry) {
				continue
			}
			last = name
			retry = time.Now().Add(10 * time.Minute)
			v := p.inventory.Snapshot()
			if v.Port < 1 || v.Version == "" || v.OllamaModel(domain.ModelRef{Provider: "ollama", Name: name}).Valid() {
				continue
			}
			if pullTitleModel(ctx, v.Port, name) == nil {
				fresh, err := p.inventory.Refresh(ctx, 0)
				model := installed(fresh, name)
				if err == nil && fresh.Port == v.Port && model.Text && model.ConfiguredContext != model.MaxContextTokens && configureNative(ctx, v.Port, model) {
					_, _ = p.inventory.Refresh(ctx, 0)
				}
			}
		}
	}
}

func pullTitleModel(ctx context.Context, port int, name string) error {
	timeout, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	return pullOllama(timeout, port, name, nil)
}

func pullOllama(timeout context.Context, port int, name string, progress func(int64, int64)) error {
	body, err := json.Marshal(map[string]any{"model": name, "stream": progress != nil})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(timeout, "POST", fmt.Sprintf("http://127.0.0.1:%d/api/pull", port), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 128<<20))
	totals := map[string]int64{}
	completed := map[string]int64{}
	var total, done int64
	var last time.Time
	for resp.StatusCode == 200 {
		var result struct {
			Status, Digest, Error string
			Total, Completed      int64
		}
		err = decoder.Decode(&result)
		if err != nil || result.Error != "" {
			break
		}
		if result.Status == "success" {
			if progress != nil && total > 0 {
				progress(total, total)
			}
			return nil
		}
		if progress == nil || result.Digest == "" || result.Total <= 0 || result.Total > 1<<40 || result.Completed < 0 || result.Completed > result.Total || len(totals) > 128 {
			continue
		}
		total += result.Total - totals[result.Digest]
		done += result.Completed - completed[result.Digest]
		totals[result.Digest] = result.Total
		completed[result.Digest] = result.Completed
		if time.Since(last) > 500*time.Millisecond {
			progress(done, total)
			last = time.Now()
		}
	}
	return fmt.Errorf("model download failed (HTTP %d)", resp.StatusCode)
}

func (p *inferencePool) ensureTitleModel(admin bool, model domain.ModelRef) error {
	if !admin || model.Provider != "ollama" || !domain.ValidTitleModel(model.Name) {
		return httpapi.ErrDenied
	}
	select {
	case p.titleDownloads <- model.Name:
	default:
	}
	return nil
}
