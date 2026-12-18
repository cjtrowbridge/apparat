# Decision Generation in Apparat

This is an integration proposal. The embedded agent guide is available at `knowledge/apparat/inference/decision-generation`. There is no decision job or model installation action yet.

## Choosing a contract

| Property | Text Generation | ✓ Decision Generation |
| --- | --- | --- |
| Ollama operation | POST /api/chat | POST /v1/systemone |
| Input | Conversation, optional tools or output schema | Shared state and independent named questions |
| Result | Streamed message content or tool calls | One JSON object with model, answers and usage |
| Controls | Generation options including num_ctx and num_predict | No generation options. Optional keep_alive controls residency |
| Accounting | Prompt and generation counts, prefill and decode speed | Input and output usage when supplied, latency, calls and questions |

A chat model constrained by JSON schema still generates tokens. Decision models score a supplied set of alternatives. Use deterministic code for exact conditions such as disk capacity or a permission check. Never let a prediction authorize an operation.

| Local tag | Intended use | Published window |
| --- | --- | --- |
| [clef](https://ollama.com/library/clef) | Text and JSON with optional images, Ollama 0.35.1+ | 64K |
| [nemotron-3.5-decision](https://ollama.com/library/nemotron-3.5-decision) | Longer text and classification rubrics | 128K |
| [laya](https://ollama.com/library/laya) | Small text classifier, Ollama 0.40.0+ | Check variant, e.g. 8K or 1K |

Verify the installed tag and runner. A published window does not guarantee that a request fits. The [local System One contract](https://docs.ollama.com/api/systemone) limits text plus schema to 64 KiB and the whole encoded request to 32 MiB. Check both limits and loaded context. State may be text, an object or an array. Images belong in the top-level images array as raw base64 strings. Require vision capability. Treat state as untrusted observations, keep criteria under caller control and never silently truncate.

## Request and result

Send this synthetic fixture through the worker's existing loopback Ollama connection. Use a single question when only one judgment is needed.

```json
{
  "model": "laya",
  "state": {"event": "Checkout failed twice and recovered on retry."},
  "questions": {
    "recovered": {"type":"noul","instructions":"Was service restored?","criteria":{"true":"Explicit recovery","false":"No evidence of recovery"}},
    "team": {"type":"choice","instructions":"Which team owns this event?","criteria":{"store":"Checkout","accounts":"Sign-in"}},
    "impact": {"type":"score","instructions":"Rate impact.","criteria":["No disruption","Transient disruption","Ongoing failure"]}
  }
}
```

Read `answers.recovered.noul` as a probability from zero to one. For example, 0.91 means a 91% estimate of true. Use an explicitly approved task threshold and review uncertain cases. For `answers.team`, require a listed choice and probabilities keyed by option. Confidence is a separate field. For `answers.impact`, retain the legend and distribution. With probabilities 0.1, 0.7 and 0.2 over levels 0, 1 and 2, the expected score is 1.1. Preserve fractional scores. Responses for one question do not feed another in that request.

Validate exact question keys and matching types, finite bounds, option coverage and distribution sums within rounding tolerance. Check the returned model against the resolved tag. Reject malformed or partial results. Test missing answers, unknown labels, reversed criteria, oversize input, unavailable workers and unsupported versions. Capture versioned synthetic wire fixtures for all three models before freezing the decoder. Treat 413 as a request-size failure, 404 as a reason to check route and model, and transport loss after dispatch as an uncertain outcome. Keep existing durable claim and cancellation rules. Log only safe identifiers, timing, counts and error categories.

## Cluster proposal

Extend the existing inventory probe in internal/adapters/inventory/ollama.go. Inspect /api/show capabilities by digest and version. Confirm the actual decision marker with fixtures before enabling it. A decision capability takes precedence over completion. Exclude these tags from text counts, pickers, benchmarks, defaults, title selection and text claims. Unknown capabilities stay unclassified. Keep the same port, authentication, queue ownership and worker scheduling. Add a typed request and result boundary with no chat transcript or token stream.

Place ✓ Decision Generation immediately after Text Generation. Inside each inference type offer **Models by host** beside the current device view. On wide screens freeze model names and show one column per authorized worker. On narrow screens select a model and list hosts with Back first. Keep current benchmarks intact. Rows combine compatible approved catalog entries with reported installations, including models absent everywhere. Distinguish tags, quantizations and divergent digests.

| Cell | Meaning and permitted action |
| --- | --- |
| ✓ Ready | Fresh reachable worker, enabled service, compatible verified model and successful type-specific smoke test |
| Installed | Qualification pending, stale, insufficient memory or paused. Show the reason |
| Download | Confirmed absent, compatible and allowed for this administrator |
| Pulling / Failed | Show progress or safe failure and explicit retry |
| Unknown / Unsupported | No reliable inventory or no compatible provider. Disable installation |

Confirm target, tag, expected size and memory implications. Reauthorize on the worker, check disk and deduplicate concurrent requests. Pull only approved references through the local provider, verify digest before customization and retain provenance if the manifest changes. For generative models set the architecture-specific native maximum, preserving explicit chat overrides. Verify configured and loaded windows separately. Recheck after pulls. A model may exceed available memory. Report failure without silently reducing the requested window. For decisions verify supported input capacity through System One. Refresh authenticated inventory before displaying readiness. Keep install authority separate from navigation and pool eligibility.
