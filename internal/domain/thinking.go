// Represents an optional native thinking value on a durable chat turn and packet.
// The canonical JSON spelling distinguishes a provider string from a boolean.
package domain

import (
	"encoding/json"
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
		return "Model default"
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
