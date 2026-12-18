// Stages a native default only for an explicitly ordered new Ollama model.
// Promotion requires unchanged source digest and equivalent provider metadata.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type modelManifest struct {
	Parameters, Modelfile, Template, System string
	Info                                    map[string]any `json:"model_info"`
	Details                                 map[string]any
	Serving                                 int `json:"serving_context_length"`
	Capabilities                            []string
}

func (m modelManifest) normalized() modelManifest {
	delete(m.Details, "parent_model")
	lines := []string{}
	for line := range strings.SplitSeq(m.Parameters, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] != "num_ctx" {
			lines = append(lines, strings.Join(fields, " "))
		}
	}
	slices.Sort(lines)
	m.Parameters = strings.Join(lines, "\n")
	m.Serving = 0
	weights := []string{}
	for line := range strings.SplitSeq(m.Modelfile, "\n") {
		if strings.HasPrefix(line, "FROM ") || strings.HasPrefix(line, "ADAPTER ") {
			weights = append(weights, line)
		}
	}
	m.Modelfile = strings.Join(weights, "\n")
	return m
}
func configureNative(ctx context.Context, port int, m domain.InventoryModel) bool {
	if m.MaxContextTokens <= 0 || !m.Decision && !m.Text || m.Digest == "" {
		return false
	}
	client := http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	api := func(call context.Context, method, path string, data any, out any) bool {
		raw, _ := json.Marshal(data)
		req, err := http.NewRequestWithContext(call, method, fmt.Sprintf("http://127.0.0.1:%d/api/%s", port, path), bytes.NewReader(raw))
		if err != nil {
			return false
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		defer func() {
			_ = resp.Body.Close()
		}()
		return resp.StatusCode == 200 && (out == nil || json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out) == nil)
	}
	digest := func(name string) string {
		var tags domain.WorkerInventory
		if !api(ctx, "GET", "tags", nil, &tags) {
			return ""
		}
		return installed(tags, name).Digest
	}
	show := func(name string, out *modelManifest) bool {
		return api(ctx, "POST", "show", map[string]string{"model": name}, out)
	}
	var before, stage, after modelManifest
	if !show(m.Name, &before) || before.Info == nil || digest(m.Name) != m.Digest {
		return false
	}
	tmp := "apparat-stage-" + commandID() + ":latest"
	var status struct{ Status string }
	if !api(ctx, "POST", "create", map[string]any{"model": tmp, "from": m.Name, "parameters": map[string]int{"num_ctx": m.MaxContextTokens}, "stream": false}, &status) || status.Status != "success" {
		return false
	}
	defer api(context.WithoutCancel(ctx), "DELETE", "delete", map[string]string{"model": tmp}, nil)
	if !show(tmp, &stage) || stage.Serving != m.MaxContextTokens || before.normalized().Modelfile == "" || !reflect.DeepEqual(before.normalized(), stage.normalized()) {
		return false
	}
	id := digest(tmp)
	if id == "" || digest(m.Name) != m.Digest || !api(ctx, "POST", "copy", map[string]string{"source": tmp, "destination": m.Name}, nil) {
		return false
	}
	return digest(m.Name) == id && show(m.Name, &after) && after.Serving == m.MaxContextTokens
}
