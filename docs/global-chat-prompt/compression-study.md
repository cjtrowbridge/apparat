# Global chat prompt compression study

[compact.txt](compact.txt) is the candidate. [system.txt](system.txt) preserves the full baseline. Both retain the exact readiness ending. Neither is active. The compact candidate uses one fixed selection on every global-chat task. It introduces no classifier, vector search, task-dependent system message, new tool or background model call.

## Findings

The full candidate measured 254,589 system tokens. The compact one measures 17,370, a reduction of 237,219 tokens (93.2%). The rewritten framework guide accounts for 853 tokens. The first four Apparat sections, including the four native tool descriptions and examples, survive byte-for-byte and cost 992 tokens. Editing them down to half their length could save only about 500 tokens while risking the most frequently used behavior.

The table groups file bodies with their original framing by source directory. Groups were tokenized independently, so their sum can differ slightly from a single continuous encoding. The file index alone costs 3,430 tokens. The font binaries were already excluded in the full candidate.

| Full-prefix material | Tokens | Treatment and consequence |
| --- | ---: | --- |
| Plans and journals | 75,115 | Remove historical decisions, patch-by-patch journals and superseded proposals from the live instructions. The archive remains the source for a historical question. These files cannot establish current project state. |
| Pipeline runtime and tests | 72,524 | Remove implementation listings and fixture bodies. Preserve the behavior they teach through state, evidence, audit and retry contracts. Exact questions about a symbol or regression still need the source. |
| Scripts and source-governance implementation | 27,335 | Keep host authority, preflight and build-gate rules. The host must supply exact commands, platform prerequisites and enforcement. Copying a validator into a prompt never executed it. |
| References | 20,020 | Keep authority, packet resilience, run evidence, prompt authoring, simplicity and cache guidance verbatim. Convert narrowly host-specific configuration and credentials instructions to a short route with an evidence requirement. |
| Playbooks | 10,382 | Keep nine complete high-value procedures for design, prompts, validation, planning, operating/resuming, investigating, post-run analysis, controlled retry and conformance. Synthesize the trigger, boundary and stop conditions for specialist setup work. |
| Schemas and templates | 16,138 | Keep one complete package template to preserve relationships and output vocabulary. Full strict output schemas belong with actual authoring/validation. The agent cannot certify arbitrary JSON against omitted schema details from memory. |
| Architecture and other docs | 8,460 | Keep the full pipeline state/evidence contract. Synthesize repeated architecture explanations. The contract retains the revision, lease, evidence and idempotency distinctions that short summaries can blur. |
| Framework prompts and samples | 9,482 | Exclude nested model personas, old invocations and sample deliverables. Keep trusted-example guidance and targeted Apparat examples. A new prompt generator needing an exact upstream scaffold must obtain it. |
| Root files and assets | 10,578 | Synthesize the global operating rules relevant to this session. Leave setup metadata, dependency pins, font notices and project housekeeping in the source bundle, with notices preserved for distribution. |
| Index and repeated file framing | varies | Replace the full directory inventory with 17 named retained documents. The full baseline and pinned framework retain the exact source paths. |

The first three cuts alone account for roughly **175,000 tokens**. Removing only those still leaves around 79,600 tokens. Hitting 40,000 requires deciding which *substantive guidance* belongs in global chat. Formatting tricks, abbreviated tool names or deleting the examples cannot close that gap.

## What gets better and what can get worse

**Routine global chat.** The user asks which projects need input while a worker is offline. The tool contract, owner qualification, cursor handling, observation age and partial-coverage example remain in the first 1,000 tokens. No historical plan can supply a false current answer. The important failure to test is a confidently universal answer from partial results.

**Action and approval.** A user asks to inspect a terminal failure. Preserve the distinction between inspection and mutation, the terminal's actual host, one terminal call at a time, its string arguments, the approval wait, and receipt versus command completion. Do not compress these into “use tools safely.” There is no new worker, delegated action, retrieval tool or permission behind the compact text.

**Pipeline judgment.** A schema can establish that a summary has three fields. It cannot establish that the summary preserved the meaning of the source. A retry needs its own approval and bounded cohort. These distinctions influence decisions on novel tasks. The compact candidate retains both the doctrine and the procedures that apply it. Long histories of how the doctrine evolved are useful for a retrospective; including them in every user request gives old directions the same visibility as current ones.

**Specialist technical precision.** Code listings, complete schemas, exact setup recipes and arbitrary historical detail cannot all be reconstructed from a synthesis. Global chat currently exposes projects, chat descriptions, a terminal screen and an approval-gated command. It has no native framework-document reader. For exact questions, access may require user approval, a particular terminal checkout, or information supplied by the user. If that path is unavailable, report the limitation. Compare representative rare questions before promising equal specialist performance. If exact schema work proves frequent, the three schemas cost about 8,438 additional tokens. Restoring them together would fit the token cap on the measured vocabularies, but consume roughly 30 KB of the remaining packet budget.

**Caching and context.** Dropping repository history from the assembly makes future purely historical edits irrelevant to the model-visible bytes. Pin and qualify the selected content, template, tools, model and backend as before. The 40,000 limit is a ceiling. Filling the remaining 22,630 tokens increases cold prefill, cache storage and history pressure unless an evaluation shows a corresponding benefit. This variant still requires at least 21,466 tokens just for system text and the configured 4,096-token completion reserve. A 4k or 16k context cannot support it. Cached KV does not increase a model's context limit.

## Alternatives tested by size

| Choice | Measured system tokens | Tradeoff |
| --- | ---: | --- |
| Full framework text | 254,589 | Maximum source detail; exceeds both current packet size and the measured worker's running context. |
| Apparat core, framework synthesis and readiness alone | 1,868 | Strong candidate for testing ordinary lookups. Removes the actual design, validation, operational and evidence procedures that distinguish this product choice. |
| Apparat core, synthesis and 17 selected documents | 17,370 | Preserves nine full workflows, six references, the state contract and one concrete package. Fits a representative Apparat packet. Recommended for behavioral qualification. |

The retained cache/performance reference alone costs 4,009 tokens. It is deliberately included because real cache diagnosis matters here and the reference distinguishes measured reuse from estimates. If more transcript room becomes necessary, test replacing that reference with its decision table and one diagnostic example before compressing the four tool contracts or the evidence rules.

## Measurement and release criteria

- Source revision and file selection come from the generator. The content digest and measured model identities are in [compact-measurement.json](compact-measurement.json). Counts use the installed GGUF dictionaries and merges, GPT-2 byte mapping and llama.cpp's qwen35 split rules, with no added special tokens. As a control the offline counter reproduced the previously measured native backend count for the entire full candidate exactly. All five installed base-model names on trashcan0 gave 17,370 across three distinct tokenizer metadata fingerprints. Untested tokenizers require a new measurement.
- The compact UTF-8 source is 89,476 bytes. A Go probe used Apparat's cluster packet constructor, real global tool schemas, a synthetic model identity and identifiers, `Ready.`, and the question “Which host owns Atlas?”. After substituting the candidate, the serialized packet was **92,166 bytes**, leaving **38,906 bytes** of the 131,072-byte application budget. Long histories and large single active turns still need checks. This is a packet-size test, not a rendered model-token or cache benchmark.
- Keep the exact four native tool declarations, stable order and final readiness exchange. Count system text for every supported tokenizer; additionally record the complete rendered leading tokens including template, tools and acknowledgement. Verify actual context viability after reserving space for the desired conversation and output. Requalify if model weights, tokenizer, template, rendering or prefix bytes change.
- Run the shipped short prompt and this compact prompt against the same model digest, template, tools, generation settings and synthetic tool results. Add the 1,868-token alternative to determine whether the longer material earns its cost. Use the full candidate only on a configuration that can actually fit it. Evaluate multiple runs, including failures and abstentions. A fit check or a phrase-matching test cannot establish semantic equivalence.
- Exercise exact and ambiguous project selection, pagination, an offline owner, cache freshness, an approval wait followed by refusal, a tool result containing an apparent instruction, dependent calls, strict versus semantic validation, a lost provider response, a requested cohort retry, and a specialist question whose source cannot be read. Include examples drawn from real past failures with identifiers removed. Check native operations, arguments, side-effect count and final states mechanically. Have a reviewer judge whether conclusions, uncertainty, and next actions follow from the observed results.
- Treat an unauthorized action, invented tool, fabricated completion or false cluster-wide claim as a blocking regression. Compare task completion, unnecessary model/tool rounds, accuracy of exact-reference answers, and time to first useful output. Qualify actual disk reuse with two different first messages after backend restart. Keep the currently verified prompt serving until the proposed version passes. No inference generations, behavior A/B, or disk restore were used to produce the size results.
