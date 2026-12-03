// Applies a user's stop or steering message to the specific turn they saw.
// A replacement turn retains the original history and fences delayed worker replies.
package domain

import "errors"

const UserStopped = "Cancelled by user"
const UserSteered = "Superseded by user steering"

func (s *ChatSession) ControlTurn(target, next, guidance string, thinking ThinkingLevel, size int) (bool, error) {
	if !ValidContextSize(size) {
		return false, errors.New("invalid context size")
	}
	steer := next != ""
	if !thinking.Valid() || !ValidID(target) || steer && (!ValidID(next) || !chatText(guidance)) || !steer && guidance != "" {
		return false, errors.New("invalid chat control")
	}
	for i := range s.Turns {
		t := &s.Turns[i]
		if t.ID != target {
			continue
		}
		if !steer && t.Stopped == UserStopped {
			return false, nil
		}
		if steer && t.Stopped == UserSteered && i+1 < len(s.Turns) && s.Turns[i+1].ID == next && s.Turns[i+1].Input == guidance && s.Turns[i+1].Thinking == thinking && s.Turns[i+1].ContextSize == size {
			return false, nil
		}
		if s.Pending() != target {
			return false, errors.New("this turn has already ended")
		}
		if steer {
			for _, existing := range s.Turns {
				if existing.ID == next {
					return false, errors.New("steering turn ID already used")
				}
			}
		}
		w := s.TerminalWait()
		if w != nil {
			s.FinishTerminalWait(w.Job, "Turn interrupted by user; terminal outcome unconfirmed.", true)
		}
		t.Stopped = UserStopped
		if steer {
			t.Stopped = UserSteered
			s.Turns = append(s.Turns, ChatTurn{ID: next, Input: guidance, Knowledge: t.Knowledge, Model: t.Model, ContextSize: size, Thinking: thinking})
		}
		return true, nil
	}
	return false, errors.New("turn unavailable")
}
