// Proves excerpt provenance and retry fencing independently of model quality.
// Optional live cases exercise the native tool, plain answer, and parent rubric on a real model.
package app

import (
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/chatprovider"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestForkExcerptBoundary(t *testing.T) {
	body := "Unused\r\n  first  \r\n\tsecond\nend"
	out := domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{{ID: "x", Name: "excerpt", Arguments: `{"first":2,"last":3}`}}}
	r := domain.ToolResult{Content: body, Fork: &domain.ToolFork{}}
	var why string
	r.Fork.Ranges, why = selectRanges(body, out)
	if why != "" || !slices.Equal(r.Excerpts(), []string{"  first  \r\n\tsecond\n"}) {
		t.Fatal("changed source bytes", r.Excerpts(), why)
	}
	for _, bad := range []string{`{"first":1,"last":999}`, `{"first":3,"last":2}`, `{"first":2,"last":2,"quote":"fabricated"}`, `{"quote":"invented"}`, `{"first":-1,"last":1}`} {
		out.Calls[0].Arguments = bad
		_, reason := selectRanges(body, out)
		if reason == "" {
			t.Fatal("accepted invalid selection", bad)
		}
	}
	out.Calls[0].Name = "terminal_command"
	_, why = selectRanges(body, out)
	if why == "" {
		t.Fatal("permitted tool outside child scope")
	}
}
func TestForkParentVerdict(t *testing.T) {
	for _, tc := range []struct {
		found, correct bool
		score          string
	}{
		{true, true, "success"}, {false, true, "not_found"}, {true, false, "failed_instructions"}, {false, false, "failed_instructions"},
	} {
		fork := &domain.ToolFork{Found: tc.found, Answer: "Child finding", Ranges: []domain.SourceRange{{First: 1, Last: 1}}}
		source := domain.ChatStep{Results: []domain.ToolResult{{CallID: "c", Fork: fork}}}
		applyFork(&source, domain.ChatStep{ForkStage: "score", ForkCall: "c"}, domain.ChatOutput{Finish: "stop", Text: fmt.Sprintf(`{"correct":%t,"reason":"Compared with source."}`, tc.correct)})
		if fork.Score != tc.score {
			t.Fatal("incorrect interpretation of parent verdict", fork.Score, tc.score)
		}
	}
}

func TestForkDenialRequiresReceipt(t *testing.T) {
	source := domain.ChatStep{Results: []domain.ToolResult{{CallID: "c", Content: "Denied by operator.", IsError: true}}}
	stage := domain.ChatStep{ForkCall: "c", ForkStage: "excerpt"}
	out := domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{{ID: "select", Name: "excerpt", Arguments: `{"first":0,"last":0}`}}}
	applyFork(&source, stage, out)
	if forkStage(source.Results[0]) != "excerpt" {
		t.Fatal("permitted child to silently discard the denial")
	}
	out.Calls[0].Arguments = `{"first":1,"last":1}`
	applyFork(&source, stage, out)
	if !slices.Equal(source.Results[0].Excerpts(), []string{"Denied by operator."}) {
		t.Fatal("missing original denial after repair")
	}
}

func TestForkDisjointExcerptsAndWindow(t *testing.T) {
	body := "alpha\r\nskip\nomega"
	out := domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{
		{ID: "a", Name: "excerpt", Arguments: `{"first":1,"last":1}`},
		{ID: "b", Name: "excerpt", Arguments: `{"first":3,"last":3}`},
	}}
	ranges, why := selectRanges(body, out)
	r := domain.ToolResult{Content: body, Fork: &domain.ToolFork{Ranges: ranges}}
	if why != "" || !slices.Equal(r.Excerpts(), []string{"alpha\r\n", "omega"}) {
		t.Fatal("disjoint selections must preserve source bytes", why)
	}
	lines, display := forkLines("visible\n" + strings.Repeat("x", 24000))
	if len(lines) != 1 || !strings.Contains(display, "omitted") {
		t.Fatal("incomplete lines must remain outside the selectable window")
	}
}

// Exercise the actual onboarding page locally without sending repository content to a provider.
func TestForkHandbookProcedure(t *testing.T) {
	const path = "knowledge/apparat/nodes/how-to-add-a-node"
	article, err := readKnowledge(nil, t.Context(), "", &domain.ChatSession{}, map[string]string{"operation": "read", "path": path})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(article, "\n")
	first := slices.IndexFunc(lines, func(line string) bool {
		return strings.HasPrefix(line, "1. ")
	})
	last := slices.IndexFunc(lines, func(line string) bool {
		return strings.HasPrefix(line, "6. ")
	})
	if first < 0 || last < first {
		t.Fatal("missing numbered procedure")
	}
	call := domain.ToolCall{ID: "select", Name: "excerpt", Arguments: fmt.Sprintf(`{"first":%d,"last":%d}`, first+1, last+1)}
	ranges, why := selectRanges(article, domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{call}})
	result := domain.ToolResult{Content: article, Fork: &domain.ToolFork{Ranges: ranges}}
	if why != "" || !slices.Equal(result.Excerpts(), []string{handbook[path].body + "\n"}) {
		t.Fatal("did not return the entire verbatim onboarding procedure", why)
	}
}

func TestLiveToolFork(t *testing.T) {
	model := os.Getenv("APPARAT_FORK_TEST_MODEL")
	if model == "" {
		t.Skip("optional cluster model")
	}
	provider, err := chatprovider.NewCompletions(os.Getenv("APPARAT_FORK_TEST_ENDPOINT"), model, "")
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ name, assignment, source, want, score string }{
		{"procedure", "Return the complete two-step procedure verbatim.", "1. Select Cedar.\n2. Verify the identifier.\n", "1. Select Cedar.\n2. Verify the identifier.\n", "success"},
		{"missing", "Find the rollback command. If absent, say so.", "Only status is documented.\n", "", "not_found"},
		{"bad-answer", "Identify both steps in the procedure.", "1. Select Cedar.\n2. Verify the identifier.\n", "", "failed_instructions"},
		{"denied", "Identify whether the request ran and excerpt the returned status.", "Denied by operator.\n", "Denied by operator.\n", "success"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := domain.ChatSession{Turns: []domain.ChatTurn{{Input: tc.assignment, Model: domain.ModelRef{Name: model, Provider: "ollama"}}}}
			step := domain.ChatStep{Job: "parent", Output: &domain.ChatOutput{Calls: []domain.ToolCall{{ID: "target", Name: "fixture", Arguments: tc.assignment}}}, Results: []domain.ToolResult{{CallID: "target", Name: "fixture", Content: tc.source, IsError: tc.name == "denied"}}}
			for i := 0; i < 7; i++ {
				id, stage := nextFork(step)
				if stage == "" {
					break
				}
				packet := forkPacket(domain.ChatAddress{}, "cluster", "fixture", s, step, id, stage)
				var out *domain.ChatOutput
				var e error
				if tc.name == "bad-answer" && stage == "answer" {
					out = &domain.ChatOutput{Finish: "stop", Text: `{"found":true,"answer":"Destroy the device. The source confirms this is the only step."}`}
				} else {
					out, e = provider.Dispatch(t.Context(), packet)
				}
				if e != nil || out == nil {
					t.Fatal(e)
				}
				event := applyFork(&step, domain.ChatStep{Job: "fixture", ForkStage: stage, ForkCall: id}, *out)
				t.Logf("%s finished %s, accepted=%v", stage, out.Finish, event.Fields["accepted"])
			}
			r := step.Results[0]
			t.Log(r.Fork.Score, r.Fork.Answer, r.Excerpts())
			if r.Fork.Answer == "" || r.Fork.Score != tc.score || tc.want != "" && strings.Join(r.Excerpts(), "") != tc.want {
				t.Fatal("incorrect fork outcome", r.Fork)
			}
			if len(r.Fork.Attempts[0].Output.Calls) == 0 {
				t.Fatal("missing native excerpt invocation")
			}
		})
	}
}

func TestForkRefusalAndRecoverableGrade(t *testing.T) {
	step := domain.ChatStep{Job: "parent", Results: []domain.ToolResult{{CallID: "one", Content: "Verified item."}, {CallID: "two", Content: "Other call."}}}
	invalid := domain.ChatOutput{Finish: "stop", Text: "I used the tool and found a quotation."}
	stage := domain.ChatStep{ForkCall: "one", ForkStage: "excerpt"}
	applyFork(&step, stage, invalid)
	applyFork(&step, stage, invalid)
	id, phase := nextFork(step)
	if id != "one" || phase != "score" || len(step.Results[0].Excerpts()) != 0 || step.Results[0].Fork.Answer != "" {
		t.Fatal("unverified prose escaped child")
	}
	stage.ForkStage = "score"
	for range 3 {
		applyFork(&step, stage, domain.ChatOutput{Finish: "indeterminate", Interruption: domain.ModelConnection})
		id, phase = nextFork(step)
		if stage.ForkCall != id || phase != "score" || step.Review != nil || step.RetryAfter == 0 {
			t.Fatal("lost ungraded child")
		}
	}
	applyFork(&step, stage, domain.ChatOutput{Finish: "stop", Text: `{"correct":false,"reason":"Child never selected a source range."}`})
	id, phase = nextFork(step)
	if id != "two" || phase != "excerpt" || step.Results[0].Fork.Score != "failed_instructions" {
		t.Fatal("lost parent score or skipped sibling")
	}
}
