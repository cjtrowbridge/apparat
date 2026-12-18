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
	body, err := json.Marshal(map[string]any{"model": name, "stream": false})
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
	var result struct{ Status string }
	err = json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&result)
	if err != nil || resp.StatusCode != 200 || result.Status != "success" {
		return fmt.Errorf("title model download failed (HTTP %d)", resp.StatusCode)
	}
	return nil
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
