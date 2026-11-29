// Estimates context from the same bounded message history and tool declarations used at dispatch.
// The project owner includes checkout instructions in its estimate without sending them to the GUI.
package app

import (
	"encoding/json"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (n *Runtime) GlobalContextUsed(s domain.ChatSession) int {
	return estimateChatUsage(s, "global/"+n.PlanningUser(), "")
}

func estimateChatUsage(s domain.ChatSession, project, policy string) int {
	a := domain.ChatAddress{Project: project, Session: s.ID}
	packet, err := chatPacket(a, "cluster", "", s, policy, false)
	if err != nil && len(s.Turns) > 0 {
		// An oversized active turn still needs to be visible in the estimate.
		packet.Messages = append(packet.Messages, chatMessages(s.Turns[len(s.Turns)-1], true)...)
	}
	tools, _ := json.Marshal(packet.Tools)
	size := len(packet.System) + len(tools)
	for _, m := range packet.Messages {
		size += len(m.Text) + len(m.Role) + len(m.CallID) + 12
		if len(m.Calls) > 0 {
			b, _ := json.Marshal(m.Calls)
			size += len(b)
		}
	}
	return domain.EstimatedChatTokens(size)
}
