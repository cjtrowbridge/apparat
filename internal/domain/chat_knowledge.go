// Carries bounded, read-only observations from the sending device with the admitted turn.
// Global sessions are private; a shared project receives only anonymous action kinds.
package domain

import "unicode/utf8"

type ChatKnowledge struct {
	Actions                                  []string
	Nodes                                    []string
	ActionsPartial, NodesPartial, NodesKnown bool
}

func (k *ChatKnowledge) Valid() bool {
	if k == nil {
		return true
	}
	for _, rows := range [][]string{k.Actions, k.Nodes} {
		total := 0
		for _, row := range rows {
			total += len(row) + 1
			if len(row) > 512 || !utf8.ValidString(row) || total > 16384 || len(rows) > 512 {
				return false
			}
		}
	}
	return true
}

func AddKnowledgeRow(rows *[]string, total *int, row string) bool {
	if len(*rows) >= 512 || len(row) > 512 || *total+len(row)+1 > 16384 {
		return false
	}
	*rows = append(*rows, row)
	*total += len(row) + 1
	return true
}
