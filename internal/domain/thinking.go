// Represents an optional native thinking value on a durable chat turn and packet.
// The canonical JSON spelling distinguishes a provider string from a boolean.
package domain

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode"
)

type ThinkingLevel string

func (l ThinkingLevel) Valid() bool {
	switch l {
	case "", "true", "false":
		return true
	}
	var s string
	err := json.Unmarshal([]byte(l), &s)
	return err == nil && s != "" && len(s) <= 64 && strings.IndexFunc(s, unicode.IsControl) < 0
}
func (l ThinkingLevel) Label() string {
	switch l {
	case "":
		return "Use global default"
	case "true":
		return "On"
	case "false":
		return "Off"
	}
	var s string
	_ = json.Unmarshal([]byte(l), &s)
	return s
}
func (o *ThinkingOptions) Supports(level ThinkingLevel) bool {
	if level == "" {
		return true
	}
	if o != nil {
		for _, v := range o.Values {
			if ThinkingLevel(v) == level {
				return true
			}
		}
	}
	return false
}

const MediumThinking ThinkingLevel = `"medium"`

func (l ThinkingLevel) SystemChoice() bool {
	return slices.Contains([]ThinkingLevel{"false", `"low"`, MediumThinking, `"high"`}, l)
}
func ResolveThinkingDefault(setting ThinkingLevel, levels []ThinkingLevel) ThinkingLevel {
	if len(levels) == 0 {
		return ""
	}
	if slices.Contains(levels, setting) {
		return setting
	}
	// On/off providers express every positive reasoning preference as true.
	if setting != "false" && slices.Contains(levels, "true") {
		return "true"
	}
	// Prefer the closest supported named level, choosing the lower on a tie.
	ranked := []ThinkingLevel{"false", `"low"`, MediumThinking, `"high"`}
	index := slices.Index(ranked, setting)
	for distance := 1; distance < len(ranked); distance++ {
		for _, i := range []int{index - distance, index + distance} {
			if i >= 0 && i < len(ranked) && slices.Contains(levels, ranked[i]) {
				return ranked[i]
			}
		}
	}
	return levels[0]
}
