// Preferences and desktop geometry are local to one node.
// Values use logical pixels and stable tab identifiers.
package domain

import (
	"regexp"
	"slices"
	"strings"
)

type Preferences struct {
	Thinking           ThinkingLevel
	TitleModel         string
	DownloadTitleModel bool
	Placement          string
	Theme              string
	Font               int
	Scale              int
	Landing            string
	Overlay            bool
	SpokenChoices      bool
}

const DefaultTitleModel = "qwen3.5:2b"

var titleModelTag = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*(/[a-zA-Z0-9][a-zA-Z0-9_.-]*)?(:[a-zA-Z0-9][a-zA-Z0-9_.-]*)?$`)

func ValidTitleModel(name string) bool {
	return len(name) <= 128 && !strings.Contains(name, "..") && titleModelTag.MatchString(name)
}

func DefaultPreferences() Preferences {
	return Preferences{Thinking: MediumThinking, TitleModel: DefaultTitleModel, Placement: "responsive", Theme: "Dark", Font: 14, Scale: 100, Landing: "projects"}
}

func (p Preferences) Valid() bool {
	return p.Thinking.SystemChoice() && ValidTitleModel(p.TitleModel) && slices.Contains([]string{"top", "bottom", "left_rail", "right_rail", "responsive"}, p.Placement) && slices.Contains([]string{"Dark", "High contrast"}, p.Theme) &&
		slices.Contains([]int{14, 16, 18, 20}, p.Font) &&
		slices.Contains([]int{75, 100, 125, 150}, p.Scale) &&
		slices.Contains([]string{"comrades", "projects", "cluster", "research", "stmpck", "settings"}, p.Landing)
}

type WindowState struct {
	Width, Height, X, Y int
	Maximized           bool
	Monitor             string
}
