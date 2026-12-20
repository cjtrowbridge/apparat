//go:build gui

// Controls one Android chat reading across message rows and layout rebuilds.
// The platform reports completion after output drains, including failure and pause.
package gui

import (
	"strings"

	"github.com/ebitenui/ebitenui/widget"
)

type messageSpeech struct {
	id     string
	button *widget.Button
}

func (g *Game) stopMessageSpeech() {
	s := &g.planning.speech
	if s.id != "" {
		g.runtimeInfo.PlayMessage("")
		s.reset()
	}
}

func (s *messageSpeech) reset() {
	if s.button != nil {
		s.button.SetText("Play")
	}
	*s = messageSpeech{}
}

func (g *Game) checkMessageVisible() {
	if g.planning.speech.button == nil {
		g.stopMessageSpeech()
	}
}

func (g *Game) pollMessageSpeech() {
	s := &g.planning.speech
	if s.id != "" && !g.runtimeInfo.MessagePlaying() {
		s.reset()
	}
}

func (g *Game) messageSpeechButton(row *widget.Container, t *bubbleTools, source string) {
	if g.runtimeInfo.PlayMessage == nil || g.runtimeInfo.MessagePlaying == nil || strings.TrimSpace(source) == "" {
		return
	}
	s := &g.planning.speech
	t.speak = func() {
		stopping := s.id == t.info.id
		g.stopMessageSpeech()
		if stopping {
			return
		}
		text := source
		if t.passage != nil {
			text = t.passage.layout.plain.String()
		} else if t.info.job != "" && t.info.job == g.preview.job && g.preview.text != "" {
			text = g.preview.text
		}
		if strings.TrimSpace(text) == "" {
			text = source
		}
		g.stopChoiceSpeech()
		s.id, s.button = t.info.id, t.play
		t.play.SetText("Stop")
		g.runtimeInfo.PlayMessage(text)
	}
	t.play = g.projectButton(row, "Play", t.speak, widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(64, 44)))
	if s.id == t.info.id {
		s.button = t.play
		t.play.SetText("Stop")
	}
}

func (g *Game) messageSpeechAction(t *bubbleTools, add registerAction) {
	if t.speak == nil {
		return
	}
	id, label := "play", "Play message"
	if g.planning.speech.id == t.info.id {
		id, label = "stop", "Stop reading message"
	}
	add("chat-message", t.info.id, id, label, "Chat / Selected message / "+label, t.speak)
}
