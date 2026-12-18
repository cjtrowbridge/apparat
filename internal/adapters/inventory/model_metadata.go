// Reads chooser capabilities at the worker from Ollama's show metadata.
// Older servers get a fallback only for an explicitly identified and verified renderer.
package inventory

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type ollamaModelInfo struct {
	ServingContext        int `json:"serving_context_length"`
	Capabilities          []string
	Parameters, Modelfile string
	ModelInfo             map[string]json.RawMessage `json:"model_info"`
	Thinking              json.RawMessage
}

func (i ollamaModelInfo) maximumContext() int {
	var arch string
	var maximum int
	err := json.Unmarshal(i.ModelInfo["general.architecture"], &arch)
	if err != nil || arch == "" {
		return 0
	}
	err = json.Unmarshal(i.ModelInfo[arch+".context_length"], &maximum)
	if err != nil || maximum < 0 {
		return 0
	}
	return maximum
}

func (i ollamaModelInfo) thinkingOptions(version string) *domain.ThinkingOptions {
	if len(i.Thinking) > 0 && string(i.Thinking) != "null" {
		var options domain.ThinkingOptions
		err := json.Unmarshal(i.Thinking, &options)
		if err != nil || len(options.Values) == 0 || len(options.Values) > 32 {
			return nil
		}
		seen := map[string]bool{}
		for index, value := range options.Values {
			canonical := thinkingValue(value)
			if canonical == "" || seen[canonical] {
				return nil
			}
			seen[canonical] = true
			options.Values[index] = json.RawMessage(canonical)
		}
		def := thinkingValue(options.Default)
		options.Default = nil
		if seen[def] {
			options.Default = json.RawMessage(def)
		}
		return &options
	}
	if version == "0.34.2" && slices.Contains(i.Capabilities, "thinking") && qwen38Renderer(i.Modelfile) {
		return &domain.ThinkingOptions{Values: []json.RawMessage{json.RawMessage("false"), json.RawMessage(`"low"`), json.RawMessage(`"medium"`), json.RawMessage(`"high"`)}, Default: json.RawMessage(`"high"`)}
	}
	return nil
}

// Modelfile text can contain multiline templates and system prompts with directive-like lines.
func qwen38Renderer(file string) bool {
	multiline := false
	for line := range strings.SplitSeq(file, "\n") {
		line = strings.TrimSpace(line)
		if !multiline && !strings.HasPrefix(line, "#") && line == "RENDERER qwen3.8" {
			return true
		}
		if (multiline || !strings.HasPrefix(line, "#")) && strings.Count(line, "\"\"\"")%2 == 1 {
			multiline = !multiline
		}
	}
	return false
}

func thinkingValue(raw json.RawMessage) string {
	switch string(raw) {
	case "true", "false":
		return string(raw)
	}
	var name string
	err := json.Unmarshal(raw, &name)
	if err != nil || !safeName(name, 64) {
		return ""
	}
	canonical, _ := json.Marshal(name)
	return string(canonical)
}
