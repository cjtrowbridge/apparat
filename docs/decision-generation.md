# Decision Generation in Apparat

For 0.2.1 preserve the [inference page requirements](ui/page-hierarchy.md#decision-generation-and-shared-inference-acceptance) and [provider qualification](verification/daemon-migration.md).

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

Open **Cluster → an inference type** for three tables with the same host columns and model rows. In Models by Host, **Copy** starts immediately from a verified LAN peer. Watch progress, cancel or read the error in that cell. A peer with an installed tag but no verified offer shows **Source unavailable**. For standard Docker workers configure read-only blob access once with `scripts/model_access.py`. **Download** requires confirmation for internet access. See [model distribution](model-distribution.md) for recommendations, source preparation, progress and cancellation. Prefill TPS and Eval TPS show measured rates. A dash means no qualifying measurement. Swipe sideways or use the column arrows on smaller displays. Cluster Status shows connection, availability, resources and performance. Device details include installed and loaded context sizes. The decision checkmark distinguishes scoring from text generation. System One does not supply ordinary chat generation rates. Pool authorization is separate.

| Cell | Meaning and permitted action |
| --- | --- |
| ✓ Ready | A fresh report includes the compatible tag and digest without a known setup failure or reported context restriction. This does not guarantee a successful load. |
| Installed | Digest missing or changed, or an unloaded decision tag has no recorded success. A validated answer or completed setup establishes readiness without another verification request. |
| Copy | Check the named LAN source and destination before selecting Copy. Copy starts immediately. Cancel setup targets only this attempt. |
| Download | Internet download. Confirmed absent, compatible and allowed for this administrator |
| Pulling / Failed | Show progress or safe failure and explicit retry |
| Unknown / Unsupported | No reliable inventory or no compatible provider. Disable installation |

Confirm the worker and exact model. Setup serializes pulls with inference, checks the disk threshold against each reported data volume and runs a type-specific smoke request once. Check the provider volume separately when using external storage. Refresh to see progress. Cancellation can leave cached data. Terminal setup results persist locally across restarts. Active pulls are interrupted on shutdown. Inspect inventory and the runner after a failure before attempting recovery.

For new text and decision installs with a different default, the worker stages a manifest with the architecture maximum. It compares layers, parameters and the source digest before promotion. Check serving_context_length in /api/show and the loaded window separately in /api/ps. Partial promotion or cleanup needs inspection. Decisions still use System One without generation knobs.

When checking a text model, compare the digest and the kind of request as well as the tag. The [Ollama chat adapter](../internal/adapters/chatprovider/ollama.go) uses the selected context for ordinary chat. It requests 16,384 tokens for a tool fork or structured response and 4,096 for a session title. A known smaller model limit still applies. A single conversation can therefore load two different windows for the same digest. Check which step ran before changing an installation. These chat settings do not apply to System One.

Compare the loaded digest, context, provider memory counters and device memory at the same time. In the [two R720 trials](../journal/2026-12-27.md#loaded-windows-and-physical-memory-on-both-r720s) the same Qwen 27B tag used about 11.3 GiB more device memory at 262144 than at 4096. A runner reporting equal size and size_vram can still leave other buffers outside those counters. After expiry the device readings can take longer to settle than the provider list.

## December 17 qualification

Ollama 0.40.21 reported decision capability for laya:latest and nemotron-3.5-decision:latest. Laya returned a probability, a choice with confidence and distribution, and a fractional score with a zero-based legend. All three single questions and the combined JSON state succeeded. The combined tagged request used 112 input tokens and zero output tokens. The reported architecture and serving windows were 8192 and 512. Nemotron reported 131072 and 130000. The active runner on trashcan0 rejected nvidia-nemotron-decision as an unsupported model type. The preceding flash attention message was informational. Treat this installation as unavailable until the provider supports it. Clef also answered a synthetic request. After staging equivalent manifests, the serving limits on trashcan0 matched the architecture lengths for Laya (8192), Clef (262144) and Nemotron (131072). A metadata change does not resolve the Nemotron startup failure. Run TestDecisionAgreement for duplicate admission, authenticated dispatch, one synthetic receipt and administrator verification.

### December 27 follow-up

On the installed 0.40.21 providers [Laya answered on trashcan0](../journal/2026-12-27.md#six-placement-checks-on-trashcan0) and [on the V100 host](../journal/2026-12-27.md#laya-placement-on-the-second-r720). Nemotron still failed on trashcan0. [Clef failed to allocate memory and Clef-2 had an unknown architecture](../journal/2026-12-27.md#remaining-decision-tags-and-larger-text-windows-on-trashcan0) there. The [Clef test on the V100](../journal/2026-12-27.md#loaded-windows-and-physical-memory-on-both-r720s) reported CUDA allocation failure. These observations apply to the tested host, tag and settings. Check the current runner before relying on the older Clef result.

## Routed access

A routed Cluster Status observation verifies a connection to a worker. In Models by Host verify the actual executor, installed tag and digest, decision capability and current readiness. Check local free space and available runtime memory there before ordering a setup. A successful relay has no bearing on model capacity. A failed runner remains unverified even after a successful download. Reconnect and inspect setup state before repeating any order. See [transport recovery](cluster-overlay.md).

## Validated examples for the decision tool

These are synthetic fixtures. Each block contains the chat tool arguments, the corresponding local provider request and a possible response, in that order. Send only the first object to the decision tool. The worker parses the questions string once. The model name must resolve to the verified local tag. The usage values demonstrate the schema. They do not estimate capacity.

The combined request evaluates independent questions from the same observation. For impact, weighting levels 0, 1 and 2 by 0.2, 0.7 and 0.1 gives 0.9. Confidence is a separate field. Route selection is a prediction and carries no authority to close a report.

### Noul

```jsonl
{"model":"laya:latest","state":"A request failed. Retry restored service.","questions":"{\"resolved\":{\"type\":\"noul\",\"instructions\":\"Did service recover?\"}}","explanation":"Assess a synthetic service incident."}
{"model":"laya:latest","state":"A request failed. Retry restored service.","questions":{"resolved":{"type":"noul","instructions":"Did service recover?"}}}
{"model":"laya:latest","answers":{"resolved":{"type":"noul","noul":0.95}},"usage":{"input_tokens":112,"output_tokens":0}}
```

### Choice

```jsonl
{"model":"laya:latest","state":"A request failed. Retry restored service.","questions":"{\"route\":{\"type\":\"choice\",\"instructions\":\"Choose a queue.\",\"criteria\":{\"review\":\"Unresolved\",\"closed\":\"Recovered\"}}}","explanation":"Assess a synthetic service incident."}
{"model":"laya:latest","state":"A request failed. Retry restored service.","questions":{"route":{"type":"choice","instructions":"Choose a queue.","criteria":{"review":"Unresolved","closed":"Recovered"}}}}
{"model":"laya:latest","answers":{"route":{"type":"choice","choice":"closed","confidence":0.86,"probabilities":{"review":0.1,"closed":0.9}}},"usage":{"input_tokens":112,"output_tokens":0}}
```

### Score

```jsonl
{"model":"laya:latest","state":"A request failed. Retry restored service.","questions":"{\"impact\":{\"type\":\"score\",\"instructions\":\"Rate disruption.\",\"criteria\":[\"None\",\"Temporary\",\"Ongoing\"]}}","explanation":"Assess a synthetic service incident."}
{"model":"laya:latest","state":"A request failed. Retry restored service.","questions":{"impact":{"type":"score","instructions":"Rate disruption.","criteria":["None","Temporary","Ongoing"]}}}
{"model":"laya:latest","answers":{"impact":{"type":"score","score":0.9,"legend":{"0":"None","1":"Temporary","2":"Ongoing"},"probabilities":{"0":0.2,"1":0.7,"2":0.1},"confidence":0.8}},"usage":{"input_tokens":112,"output_tokens":0}}
```

### Combined

```jsonl
{"model":"laya:latest","state":"A request failed. Retry restored service.","questions":"{\"resolved\":{\"type\":\"noul\",\"instructions\":\"Did service recover?\"},\"route\":{\"type\":\"choice\",\"instructions\":\"Choose a queue.\",\"criteria\":{\"review\":\"Unresolved\",\"closed\":\"Recovered\"}},\"impact\":{\"type\":\"score\",\"instructions\":\"Rate disruption.\",\"criteria\":[\"None\",\"Temporary\",\"Ongoing\"]}}","explanation":"Assess a synthetic service incident."}
{"model":"laya:latest","state":"A request failed. Retry restored service.","questions":{"resolved":{"type":"noul","instructions":"Did service recover?"},"route":{"type":"choice","instructions":"Choose a queue.","criteria":{"review":"Unresolved","closed":"Recovered"}},"impact":{"type":"score","instructions":"Rate disruption.","criteria":["None","Temporary","Ongoing"]}}}
{"model":"laya:latest","answers":{"resolved":{"type":"noul","noul":0.95},"route":{"type":"choice","choice":"closed","confidence":0.86,"probabilities":{"review":0.1,"closed":0.9}},"impact":{"type":"score","score":0.9,"legend":{"0":"None","1":"Temporary","2":"Ongoing"},"probabilities":{"0":0.2,"1":0.7,"2":0.1},"confidence":0.8}},"usage":{"input_tokens":112,"output_tokens":0}}
```
