# Apparat knowledge

## knowledge
Start here for the handbook, saved workers, visible checkouts, actions and this request.
Read a path using the knowledge tool. Children describe what you can find before you follow them. A saved registration, an available operation and a live observation answer different questions.

## knowledge/apparat
The Apparat handbook explains architecture and supported lifecycle procedures.
apparat runs the graphical console. apparatd runs a headless cluster worker. Both run the node runtime with an installation identity. A GUI can control a remote worker. The inference executor, checkout owner and terminal host can be different installations.

## knowledge/apparat/nodes
Install, claim and verify workers, including workers intended to serve models.
A worker can be enrolled before it owns a repository or serves inference. An SSH destination is a transport address. A worker fingerprint identifies its installation. The device detail in Cluster lets an administrator pause that identity while it is offline. Keep the enrollment for a later resume. Pause removes the device from active work and replication as workers acknowledge the signed change. Each inference pool also has its own Devices eligibility toggle. Disabling only a pool keeps the worker available for synchronization.

## knowledge/apparat/nodes/how-to-add-a-node
Set up a named worker from an admin workstation, claim it, then validate its requested role.
1. Read knowledge/nodes for the sending device's saved registrations. Record each target separately. A missing name establishes only the directory's coverage.
2. Use the admin's Linux amd64 or arm64 workstation with its saved Apparat identity, qualified release, installer checkout and existing trusted public-key SSH access to the target service account. The installer detects the target architecture over SSH. The target needs Linux x86_64 or aarch64, a systemd user manager, permission to enable linger, NetworkManager and Avahi. Determine access on that workstation. An offline isolated chat shell cannot reach the target.
3. From the Apparat repository on that workstation run `python3 scripts/install_worker.py HOST` once per authorized target. On a graphical workstation with ssh-askpass, OpenSSH prompts the operator directly to unlock the configured key. Run the installer and let the operator answer on that desktop. Never request the passphrase in chat. On a headless workstation the key must already be available to SSH. On first install, select the interfaces that should accept Apparat connections. Repeating --interface NAME chooses specific worker interfaces. Use --interface none for client-only access. Without a selection, unattended setup chooses the first eligible physical LAN. Keep existing grants intact during upgrades. The installer checks the release digest, smoke-tests the binary, reserves the installing identity, installs the service and checks that it is active. Use the actual approved host-account terminal only if it is on that workstation and has the prerequisites. Otherwise guide the user to this exact step. See knowledge/apparat/terminals.
4. Follow knowledge/apparat/nodes/claim-and-verify. Report service installation and verified admission separately.
5. For an inference worker, follow knowledge/apparat/inference/how-to-install-and-optimize-docker-ollama and knowledge/apparat/inference/model-selection. Verify with knowledge/apparat/inference/test-worker-readiness.
6. Summarize each target's observed identity, service, admission, model tags, test executor and result. State any pending step, its actual blocker and where to resume. A failure on one host does not establish failure on the other.

## knowledge/apparat/nodes/claim-and-verify
Confirm the intended worker fingerprint and verify admission under the installing identity.
On the same approved LAN, open Cluster → Add New Device, select the advertised hostname and compare its presented fingerprint with the independently obtained worker fingerprint from installation or the host console. On the selected host page choose I verified the fingerprint only after comparing both values. Keep disconnected declines the claim. The installing identity signs the first claim. Verify the saved worker identity and authenticated administrator access. A discovered device is only a candidate. Keep a mismatched identity disconnected. Use knowledge/nodes for saved registrations.

## knowledge/apparat/terminals
Identify the terminal host, access mode, isolated checkout and recovery operation.
An isolated shell exposes its mounted /project read-only and has isolated processes and networking. Global chat always opens a host-account shell in the actual local clone directory or bound worker checkout. terminal_open recovers the same host and shell type. A worker needs an explicit host-account grant in addition to terminal access. The GUI can select a local host-account terminal. Command approval controls execution permission; it cannot change the selected host or isolation. Knowledge reads do not need a terminal.

## knowledge/apparat/inference
Configure and validate the local model service separately from worker enrollment.
Ollama provides the model runtime. Apparat detects available models and routes work to eligible workers.

## knowledge/apparat/inference/how-to-install-and-optimize-docker-ollama
Integrate a host's Docker Ollama service with the worker and identify unqualified tuning choices.
Establish the actual target OS, GPU, driver and supported container runtime. Configure persistent model storage, accelerator access appropriate for that driver, and an Ollama port reachable on the worker's loopback interface. Verify model discovery and a load on that host. In Cluster → worker → Configure Ollama, test and save the loopback port. For compatible standalone Linux NVIDIA Docker hosts use scripts/setup_ollama.py (see --help). It sets one parallel request and one loaded model, Flash Attention, q8_0 target KV and separate q8_0 MTP draft K and V. Select the intended host ports for a new service and verify both local and LAN access. Check target and draft runner allocation logs with an MTP-capable model. The R720 cache RAM allocation is hardware-specific. Use a verified target-specific deployment procedure when available. Avoid inferring VRAM, quantization, parallelism or context capacity from a hostname. Compare measured memory use and latency before adopting an optimization. Continue with knowledge/apparat/inference/model-selection.

## knowledge/apparat/inference/model-selection
Identify the models requested for this workload and verify exact tags on the worker.
Use the chat model picker and configured global or project default for the task. Session naming has its own model setting. Confirm requested model tags or digests, capacity and available storage on the target. Use Ollama's pull operation on the actual host for an approved model, then check inventory. There is no mandatory model bundle for every newly enrolled worker. Ask for a model choice only when inference is requested and no applicable choice is known.

## knowledge/apparat/inference/test-worker-readiness
Distinguish service health, advertised capacity and a verified inference on the target.
Verify apparatd.service under the target service account. Check authenticated access to the claimed identity, refresh the worker's Ollama inventory and verify the exact model. Run a sample inference and confirm both its successful result and the recorded executor fingerprint. A pooled response from a different worker does not qualify this target.

## knowledge/nodes
Saved headless workers visible to the sending user, as observed when sending the turn.
This directory describes saved registrations. Reachability, SSH trust, GPU inventory, and completed installation on other targets require separate observations.

## knowledge/projects
Project registrations visible to this session through its existing owner-scoped catalog.
Global chat queries enrolled catalog owners and reports missing workers. Project chat reads the current checkout's registration. Pass next_cursor as cursor for another page. Use workspace Files on the checkout owner for file contents.

## knowledge/actions
Actions reported by the sending HUD and callable operations for the current chat route.
Displayed HUD actions may require interacting with the GUI and have their normal eligibility and confirmation rules. Only native tools declared for this request can be called by the model. Use Settings → Voice Commands → Browse available commands for the current on-device directory.

## knowledge/requests
The current session turn and the most recent recorded tool operation.
Read this turn's status for orientation. Tool results and individual approval decisions are recorded in the chat. A request to install a worker is not itself evidence of execution.

## knowledge/apparat/inference/decision-generation
Use a decision model for fixed alternatives, a probability or a rubric. Use chat for prose and tool calls.
Use the decision tool alone in a cluster chat. Find an installed, verified local tag in Cluster → Decision Generation → Models by Host. Prefer Laya for short text. Nemotron supports longer rubrics when its runner passes verification. Clef supports multimodal inputs upstream, but this tool currently takes text only. Never select clef, nemotron-3.5-decision or laya as a chat or title model. The knowledge tool only reads this guidance. Confirm the exact local tag, worker, Ollama version, decision capability and input modalities before proposing a call. Do not send private state to cloud models or expose the worker's loopback port.

Open **Cluster → an inference type** for three tables with the same host columns and model rows. Models by Host offers Download for missing approved tags on compatible workers you administer. Prefill TPS and Eval TPS show measured rates. A dash means no qualifying measurement. Swipe sideways or use the column arrows on smaller displays. Cluster Status shows connection, availability, resources and performance. Device details include installed and loaded context sizes. An installed decision tag alone cannot establish runner support. A validated answer or successful installation establishes readiness. If the runner reports unsupported decision model type, stop and report the exact model and provider version. Check enabled pool membership for the exact model digest. An installed model on a disabled worker can leave a turn queued. Check the actual runner before promising availability. Download requires confirmation and sets the native context default. Preserve explicit per-request limits. Never retry a pending mutation merely because the route changed.

An authorized worker adapter sends one POST /v1/systemone to its local Ollama. Example body for synthetic data
{"model":"laya","state":"Two reports failed. Retry succeeded.","questions":{"resolved":{"type":"noul","instructions":"Did the retry succeed?"},"route":{"type":"choice","instructions":"Select a queue.","criteria":{"review":"Needs investigation","closed":"Recovered"}},"impact":{"type":"score","instructions":"Rate observed impact.","criteria":["No failure","Temporary failure","Persistent outage"]}}}

Use a nonempty state string or JSON object or array. Questions share that state and cannot depend on each other's answers. For the chat tool, encode structured observations as a state string. Never pass images through this tool. Keep text and schema within 64 KiB, the entire local request within 32 MiB and the input within the model window. No messages, streaming, tools, format, num_ctx or num_predict. Split dependent decisions into separate authorized steps.

The example above is the provider request. For a global or project agent, call decision with a short explanation, exact model tag, state string and questions encoded as a JSON string. Only include observations authorized for this cluster. This is a tool argument example.

```json
{"explanation":"Assess the synthetic recovery report.","model":"laya:latest","state":"Checkout failed twice and recovered.","questions":"{\"resolved\":{\"type\":\"noul\",\"instructions\":\"Did checkout recover?\"}}"}
```

Use 1–64 questions with distinct simple names. Specify 2–26 options for choice or 2–10 levels for score. Read the result once. A pending call can still be executing after disconnect. Check its status before requesting another. Resume through the same chat. Never retry an uncertain consequential action on the strength of a model answer.

Read one JSON object. Match answers by exact question name and type. resolved.noul is P(true), never a Boolean. route.choice must be an offered key. impact.score is the expected zero-based level and can be fractional. Check legend against the ordered criteria. For choice and score inspect probabilities and confidence separately. Reject missing or extra answers, invalid keys, out-of-range probabilities, nonfinite values and malformed distributions. Use an agreed threshold or ask for review. A score cannot grant permission. Never log state, images or answer content. Report unsupported models and oversized requests, without automatic fallback to chat. Verify with synthetic examples per type before claiming readiness.

## knowledge/apparat/nodes/mesh
Reach a saved LAN worker from a phone through an authorized Linux peer on both networks.
First verify the registration and installation key using knowledge/apparat/nodes/claim-and-verify. On the intermediate peer, the owner opens Settings → Select network interfaces for Apparat to use. One selection per interface enables incoming connections and authenticated Apparat transit when saved. Keep only the networks you intend to use. Clearing all networks selects client-only operation. Upgrading preserves existing grants until an explicit save. A client-only phone can initiate requests. On the LAN side the worker needs an approved listener. No gateway selection or operating system forwarding is required.

After direct contact fails the console tries known neighbor identities. A hostname such as a MagicDNS name must resolve to a reachable listener. A peer can carry an encrypted session while the original device signs in to the final worker. Check for Connected via Apparat mesh and request a fresh read from the expected owner. A path cannot confer admin rights, register a new worker, change a vote or guarantee model availability. See knowledge/apparat/nodes/troubleshooting and knowledge/apparat/queues.

## knowledge/apparat/nodes/troubleshooting
Diagnose missing routes, stale status, identity rejection and unavailable owners in order.
Check the observation source and age. A ping proves only network reachability. Check that the console knows the peer's identity, its name resolves, Apparat stays running and unlocked, and the incoming interface still has a transit grant. Older installations can be direct-only. Check the second hop from that peer to the worker, its approved interface and its active registration. Verify a fresh authorized project or inventory read. If no path works, report coverage as unknown. Keep cached history. A paused or retired identity is excluded. On changed keys or denial, stop and verify with the owner before proceeding. Never bypass a pin, open a provider port or expand grants to cure a denial.

Use knowledge/apparat/inference/test-worker-readiness for a reachable worker with a failed runner. Use knowledge/apparat/queues/recovery for a missing owner or validator. Removing a worker permanently requires explicit administrator confirmation in Worker settings. History remains and later reuse requires setup from scratch. For temporary downtime prefer pause. Consult knowledge/apparat/nodes/mesh before changing network policy.

## knowledge/apparat/queues
Identify the permitted pool, session home, queue owner and eligible executor.
Use the current Cluster pool and task views to check service grants, enabled devices and workload support. The global chat session home handles intake. A project stays with its checkout owner. Choose a compatible model using knowledge/apparat/inference/model-selection. Submit once through the authorized operation. Follow the job ID, inspect status and retrieve the committed result. Report the executor only if confirmed by a receipt. A bridge carries traffic. It has no additional vote and cannot approve work. Use knowledge/apparat/queues/recovery after a disconnect.

## knowledge/apparat/queues/recovery
Reconcile a lost reply, pending vote or uncertain provider start before retrying.
Record the original job ID and owner. Reconnect using knowledge/apparat/nodes/mesh and request the same job or session again. Transport acknowledgement, durable submission, claim, provider start and committed result are separate events. If the owner is offline, a required validator is missing or a replica is stale, report the last confirmed state. Do not duplicate a submission or change membership to force progress. For an uncertain start ask the operator to reconcile the receipt. Request cancellation only through an available authorized operation and verify the terminal state before reporting success. See knowledge/apparat/queues.
