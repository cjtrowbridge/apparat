# Decision Generation in Apparat

The embedded agent guide is available at `knowledge/apparat/inference/decision-generation`. Cluster chats can call the decision tool. Worker administrators can order approved installations from Models by Host.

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

## Calling from chat

Call `decision` alone. The tool takes four strings. Keep the state private to the authorized cluster. Encode questions as JSON inside the string. The owner freezes a separate child packet tied to this tool step and waits for a validated receipt. The knowledge reader has no execution authority.

```json
{"explanation":"Assess the synthetic recovery report.","model":"laya:latest","state":"Checkout failed twice and recovered.","questions":"{\"resolved\":{\"type\":\"noul\",\"instructions\":\"Did checkout recover?\"}}"}
```

The local driver sends text or structured JSON state, with 1–64 named questions and a 64 KiB encoded request cap. It accepts choice maps with 2–26 labels and ordered score lists of 2–10 levels. The distribution and expected score tolerance is 0.001. Vision input and automatic token-fit checks remain pending. Avoid large inputs. Preflight checks each validator and requires an eligible host before submitting private state. Changes in availability after admission can leave a request pending. Inspect the pool before retrying and use Stop in the originating chat. A decision never approves an action.

## Cluster operation

The Ollama probe classifies the decision capability before completion. The checkmark identifies the type. In Models by Host it indicates a passed verification for the reported digest, port and Ollama version. For a narrow layout select the tag first. Pool permission is independent. Unsupported inference types have no installer.

| Cell | Meaning and permitted action |
| --- | --- |
| ✓ Ready | Fresh reachable worker, enabled service, compatible verified model and successful type-specific smoke test |
| Installed | Qualification pending, stale, insufficient memory or paused. Show the reason |
| Download | Confirmed absent, compatible and allowed for this administrator |
| Pulling / Failed | Show progress or safe failure and explicit retry |
| Unknown / Unsupported | No reliable inventory or no compatible provider. Disable installation |

Confirm the host and tag before ordering a download. The disk threshold is an estimate across reported volumes. Check the actual Ollama volume before large downloads. One explicit setup at a time runs on the worker dispatch loop. Refresh for queued, downloading, verifying or failed status. Cancelling may leave partial data in the provider cache. Restart clears the in-memory operation and verification record. Recheck inventory and use Verify on existing tags. Never assume the worker can load the whole advertised window.

For new text installations, the worker stages a manifest with the architecture maximum, compares layers and settings and checks the source digest before promotion. It checks serving_context_length separately from the loaded window. If setup fails, inspect /api/show and /api/ps before retrying. Existing installations are checked without automatic replacement. A failed promotion or interrupted cleanup may require manual inspection. Decisions use the System One runner without generation knobs.

## December 17 qualification

Ollama 0.40.21 reported decision capability for laya:latest and nemotron-3.5-decision:latest. Laya returned a probability, a choice with confidence and distribution, and a fractional score with a zero-based legend. All three single questions and the combined JSON state succeeded. The combined tagged request used 112 input tokens and zero output tokens. The reported architecture and serving windows were 8192 and 512. Nemotron reported 131072 and 130000. Its runner exited during startup with a quantized cache and flash-attention diagnostic. It remains unverified. Clef qualification is pending. Run TestDecisionAgreement for duplicate admission, authenticated dispatch, one synthetic receipt and administrator verification.

## Routed access

A routed Cluster Status observation verifies a connection to a worker. In Models by Host verify the actual executor, installed tag and digest, decision capability and current readiness. Check local free space and available runtime memory there before ordering a setup. A successful relay has no bearing on model capacity. A failed runner remains unverified even after a successful download. Reconnect and inspect setup state before repeating any order. See [transport recovery](cluster-overlay.md).
