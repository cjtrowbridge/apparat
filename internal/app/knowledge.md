# Apparat knowledge

## knowledge
Start here for the handbook, saved workers, visible checkouts, actions and this request.
Read a path using the knowledge tool. Children describe what you can find before you follow them. A saved registration, an available operation and a live observation answer different questions. Report unknown coverage when a snapshot is partial or unavailable. Recheck the current device before acting on an earlier observation.

## knowledge/apparat
The Apparat handbook explains architecture and supported lifecycle procedures.
On published 0.1.x installations apparat runs the graphical console and apparatd runs a headless worker. Each can own a node root exclusively. On a managed 0.2.1 installation the daemon owns the node and the optional Linux display attaches to it. Check the running version and service role before offering instructions. Read knowledge/apparat/architecture and knowledge/apparat/installation first. A GUI can control a remote worker. The inference executor, checkout owner and terminal host can be different installations.

## knowledge/apparat/nodes
Install, claim and verify workers, including workers intended to serve models.
A worker can be enrolled before it owns a repository or serves inference. An SSH destination is a transport address. A worker fingerprint identifies its installation. When names match, use the fingerprint beneath each name in Cluster Devices. The device detail in Cluster lets an administrator pause that identity while it is offline. Pause device and Resume device commands open the device for review. Only activate the icon above System resources with explicit authorization. Reopen the device if the current choice or access changed. Keep the enrollment for a later resume. During Pause pending the worker might still serve requests. Keep an administrator signed in and wait for the worker and active peers to confirm the signed change. Each inference pool also has its own Devices eligibility toggle. Disabling only a pool keeps the worker available for synchronization. If Pool settings requires worker ordering, open Synchronization to review the current ordering device. Changing it requires a separate decision by the owner. If a pool change is interrupted, reopen Devices in that pool and verify the executor’s current eligibility before proposing another change.

## knowledge/apparat/nodes/how-to-add-a-node
Guide the administrator through worker setup, claim and verification.
1. Check permission before any installation. If you lack either explicit target authorization or access to the approved administrator workstation, guide the administrator and leave installation pending. Stop here. A chat shell provides no installation authority. Authorized operators can read knowledge/nodes for the sending device's saved registrations. Record each target separately. A missing name establishes only the directory's coverage.
2. Use the admin's Linux amd64 or arm64 workstation with its saved Apparat identity, qualified release, installer checkout and existing trusted public-key SSH access to the target service account. The installer detects the target architecture over SSH. The target needs Linux x86_64 or aarch64, a systemd user manager, permission to enable linger, NetworkManager and Avahi. Determine access on that workstation. An offline isolated chat shell cannot reach the target.
3. From the Apparat repository on that workstation run `python3 scripts/install_worker.py HOST` once per authorized target. On a graphical workstation with ssh-askpass, OpenSSH prompts the operator directly to unlock the configured key. Run the installer and let the operator answer on that desktop. Never request the passphrase in chat. On a headless workstation the key must already be available to SSH. On first install, select the interfaces that should accept Apparat connections. Repeating --interface NAME chooses specific worker interfaces. Use --interface none for client-only access. Without a selection, unattended setup chooses the first eligible physical LAN. Keep existing grants intact during upgrades. The installer checks the release digest, smoke-tests the binary, reserves the installing identity, installs the service and checks that it is active. Use the actual approved host-account terminal only if it is on that workstation and has the prerequisites. Otherwise guide the user to this exact step. See knowledge/apparat/terminals.
4. Follow knowledge/apparat/nodes/claim-and-verify. Report service installation and verified admission separately.
5. For an inference worker, follow knowledge/apparat/inference/how-to-install-and-optimize-docker-ollama and knowledge/apparat/inference/model-selection. Verify with knowledge/apparat/inference/test-worker-readiness.
6. Summarize each target's observed identity, service, admission, model tags, test executor and result. State any pending step, its actual blocker and where to resume. A failure on one host does not establish failure on the other.

## knowledge/apparat/nodes/claim-and-verify
Confirm the intended worker fingerprint and verify admission under the installing identity.
On the same approved LAN, open Cluster → Add New Device, select the advertised hostname and compare its presented fingerprint with the independently obtained worker fingerprint from installation or the host console. On the selected host page choose I verified the fingerprint only after comparing both values. Keep disconnected declines the claim. The installing identity signs the first claim. Verify the saved worker identity and authenticated administrator access. A discovered device is only a candidate. If a name disappears after sleep or a clock correction, browse the approved network again and verify the fingerprint. Keep a mismatched identity disconnected. If the endpoint or your access changes during review, start a fresh check and compare the current key again. A previous answer cannot approve a new review. An administrator other than the owner needs a second trusted worker in the cluster to confirm access before and after comparing keys. Use knowledge/nodes for saved registrations.
A local hostname can be saved before the worker confirms the cluster name. Reopen Cluster Devices, match the installation fingerprint and check the selected worker’s label before retrying. A new name does not grant access or change the device key.
For an approved role or membership review, open Cluster settings → People and groups. Check the selected worker and compare the personal fingerprint when names repeat. A locally withdrawn review remains invalid after readmission. Reopen the page and inspect the current revision and role before a new decision. After a lost reply, verify the signed result before retrying. Reading this procedure grants no authority.
For a lost ordering device, the same personal owner can use Cluster settings → Synchronization → Recover lost authority on another authorized device. Verify the ordering change and revoke the lost device separately. Closing registration blocks new users. It still permits an existing owner key on another installation. Report suspected owner key compromise separately because these controls do not rotate the personal key.

## knowledge/apparat/terminals
Identify the terminal host, access mode, isolated checkout and recovery operation.
An isolated shell exposes its mounted /project read-only and has isolated processes and networking. Global chat always opens a host-account shell in the actual local clone directory or bound worker checkout. terminal_open recovers the same host and shell type. A worker needs an explicit host-account grant in addition to terminal access. The GUI can select a local host-account terminal. Command approval leaves the selected host and isolation unchanged. A remembered rule applies only to that user, chat, controlling device, terminal and exact command. Check the host receipt before reporting completion or requesting another execution. Knowledge reads do not need a terminal.
If an isolated terminal reports a missing Bubblewrap option, ask the owner to update Bubblewrap on the Linux Project host and reopen the terminal list. Keep the isolation requirement. Never switch to a host-account shell to work around a failed sandbox.
Chat terminal controls apply to the displayed shell. After a host, environment or session change, inspect the new screen before choosing a control again.

## knowledge/apparat/inference
Configure and validate the local model service separately from worker enrollment.
Ollama provides the model runtime. Apparat detects available models and routes work to eligible workers.

## knowledge/apparat/inference/how-to-install-and-optimize-docker-ollama
Integrate a host's Docker Ollama service with the worker and identify unqualified tuning choices.
Establish the actual target OS, GPU, driver and supported container runtime. Configure persistent model storage, accelerator access appropriate for that driver, and an Ollama port reachable on the worker's loopback interface. Verify model discovery and a load on that host. In Cluster → worker → Configure Ollama, test and save the loopback port. For compatible standalone Linux NVIDIA Docker hosts use scripts/setup_ollama.py (see --help). It sets one parallel request and one loaded model, Flash Attention, q8_0 target KV and separate q8_0 MTP draft K and V. Verify loopback access on the worker and authenticated Apparat access from permitted clients. Keep provider ports private. Check target and draft runner allocation logs with an MTP-capable model. The R720 cache RAM allocation is hardware-specific. Use a verified target-specific deployment procedure when available. Avoid inferring VRAM, quantization, parallelism or context capacity from a hostname. Compare measured memory use and latency before adopting an optimization. Continue with knowledge/apparat/inference/model-selection.

## knowledge/apparat/inference/model-selection
Identify the models requested for this workload and verify exact tags on the worker.
Use the chat model picker and configured global or project default for the task. Session naming has its own model setting. Confirm requested model tags or digests, capacity and available storage on the target. Choose text or decision generation first. Open Cluster and the relevant inference type, then check Models by Host on the actual target. Verify the administrator grant and disk and memory headroom before setup. Copy requires a verified source. Download requires confirmation. Keep explicit context overrides and never create context aliases. Check knowledge/apparat/inference/test-worker-readiness and knowledge/apparat/inference/decision-generation. There is no mandatory model bundle for every newly enrolled worker. Ask for a model choice only when inference is requested and no applicable choice is known.
Linux peer copies reserve staging space before receiving a component. For Insufficient disk, check the destination quota and both staging and provider volumes. For Cannot reserve staging space, check filesystem support for fallocate. A partial file is not an installed model. Retry through the same authorized setup and check the final runner result.

## knowledge/apparat/inference/test-worker-readiness
Distinguish service health, advertised capacity and a verified inference on the target.
Cluster hardware can include saved reports from offline members. A smaller total after a role change can reflect reduced directory access. Check which devices are still visible before diagnosing a hardware failure. If an attached Linux display shows Retrying without a contact time, check for a matching GUI and daemon update. Older daemons omit the contact time. Check Connection, Last contact and Inference for the intended worker in Devices. Verify apparatd.service under the target service account. Check authenticated access to the claimed identity, refresh the worker's Ollama inventory and verify the exact model. An installed tag can be unloaded. Check the digest and compare configured and loaded context in device details. A failed runner requires diagnosis even if the entire download completed. Run an authorized sample inference and confirm both its successful result and the recorded executor fingerprint. A pooled response from a different worker does not qualify this target.

## knowledge/nodes
Saved headless workers visible to the sending user, as observed when sending the turn.
This directory describes saved registrations. Reachability, SSH trust, GPU inventory, and completed installation on other targets require separate observations.

## knowledge/projects
Project registrations visible to this session through its existing owner-scoped catalog.
A cluster global chat queries enrolled catalog owners and reports missing workers. A local global chat reads its local registry. Project chat reads only the current checkout's registration. A missing checkout identity leaves that catalog unavailable. Verify current status with the owner before acting. Pass next_cursor as cursor for another page. Use workspace Files on the checkout owner for file contents.

## knowledge/actions
Actions reported by the sending HUD and callable operations for the current chat route.
Displayed HUD actions may require interacting with the GUI and have their normal eligibility and confirmation rules. Only native tools declared for this request can be called by the model. Use Settings → Voice Commands → Browse available commands for the current on-device directory.

## knowledge/requests
The current session turn and the most recent recorded tool operation.
Read this turn's status for orientation. Tool results and individual approval decisions are recorded in the chat. A request to install a worker is not itself evidence of execution.

## knowledge/apparat/inference/decision-generation
Choose a local scoring model and use the decision tool.
Recommended decision tags are laya:latest, clef:latest, nemotron-3.5-decision:latest and hf.co/ggml-org/Clef-2-GGUF:Q4_K_M. Keep them separate from text recommendations qwen4:35b-a3b-q4_K_M, qwen3.8:27b and qwen3.5:4b. Never substitute a similarly named package. In Models by Host select Copy on the destination to reuse a verified LAN source. Copy and Cancel setup run immediately in the cell. Download requires confirmation and uses internet bandwidth. Checking source means hashing is underway. Source unavailable means a peer reports the tag but has no verified offer. Check the installed digest and daemon read access. Standard Docker hosts use the operator-installed read-only apparat-models-UID.service. Never grant the daemon Docker control. Apparat authenticates every HTTPS registry range with the worker identity. Only the destination talks to its own loopback importer. Always confirm the source, destination, capacity and operator authorization. Never switch to an internet download after a peer failure. Cancel setup affects one attempt. Partial data can be reused after an explicit retry. Follow the latest destination revision. Last seen can include Interrupted or Cancelled. Refresh the destination for a current report. Treat 100% as byte completion only. Wait for import, full context and runner checks. Stale progress cannot establish current availability.
Use a decision model for fixed alternatives, a probability or a rubric. Use chat for prose and tool calls.
Use the decision tool alone in a cluster chat. Find an installed, verified local tag in Cluster → Decision Generation → Models by Host. Prefer Laya for short text. Nemotron supports longer rubrics when its runner passes verification. Clef supports multimodal inputs upstream, but this tool currently takes text only. Never select clef, nemotron-3.5-decision or laya as a chat or title model. The knowledge tool only reads this guidance. Confirm the exact local tag, worker, Ollama version, decision capability and input modalities before proposing a call. Do not send private state to cloud models or expose the worker's loopback port.

Open **Cluster → an inference type** for three tables with the same host columns and model rows. When names match, compare the public fingerprint beside each name before choosing a worker. Loss of access hides its cached progress, rates and copy offers. Read the source and completed bytes in the destination cell. Last seen marks a previous report. A busy worker can still show the outcome of an earlier attempt. Models by Host offers Copy from a verified peer or Download from the registry for missing approved tags on compatible workers you administer. Prefill TPS and Eval TPS show measurements for models in a current inventory. A dash means the rate is unavailable. If the worker is retrying or its report expired, refresh inventory before comparing rates. Swipe sideways or use the column arrows on smaller displays. Cluster Status shows connection, availability, resources and performance. Device details include installed and loaded context sizes. An installed decision tag alone cannot establish runner support. A validated answer or successful installation establishes readiness. If the runner reports unsupported decision model type, stop and report the exact model and provider version. Check enabled pool membership for the exact model digest. An installed model on a disabled worker can leave a turn queued. Check the actual runner before promising availability. Download requires confirmation and sets the native context default. Preserve explicit per-request limits. Never retry a pending mutation merely because the route changed. For Access withdrawn, verify participation and the initiating administrator’s current permissions. Refresh the destination before suggesting a new attempt. An unchanged Copy or Download on current versions identifies the original order. Starting again from a refreshed cancellation creates a new attempt. Cancellation cannot undo a completed import.

An authorized worker adapter sends one POST /v1/systemone to its local Ollama. The agent uses the decision tool. The adapter converts the questions string to a provider object.

Use a nonempty state string or JSON object or array. Questions share that state and cannot depend on each other's answers. For the chat tool, encode structured observations as a state string. Never pass images through this tool. Keep text and schema within 64 KiB, the entire local request within 32 MiB and the input within the model window. No messages, streaming, tools, format, num_ctx or num_predict. Split dependent decisions into separate authorized steps.

For a global or project agent, call decision with a short explanation, exact model tag, state string and questions encoded as a JSON string. Only include observations authorized for this cluster. The four argument values must all be strings. In questions, each named entry needs type and instructions. The criteria field is a keyed object for choice, an ordered array for score and absent for noul. Preserve the names and options requested by the user. This is a tool argument example.

```json
{"model":"laya:latest","state":"A request failed. Retry restored service.","questions":"{\"resolved\":{\"type\":\"noul\",\"instructions\":\"Did service recover?\"},\"route\":{\"type\":\"choice\",\"instructions\":\"Choose a queue.\",\"criteria\":{\"review\":\"Unresolved\",\"closed\":\"Recovered\"}},\"impact\":{\"type\":\"score\",\"instructions\":\"Rate disruption.\",\"criteria\":[\"None\",\"Temporary\",\"Ongoing\"]}}","explanation":"Assess a synthetic service incident."}
```

Use 1–64 questions with distinct simple names. Specify 2–26 options for choice or 2–10 levels for score. Read the result once. A pending call can still be executing after disconnect. Check its status before requesting another. Resume through the same chat. Never retry an uncertain consequential action on the strength of a model answer.

Read one JSON object. Match answers by exact question name and type. resolved.noul is P(true), never a Boolean. route.choice must be an offered key. impact.score is the expected zero-based level and can be fractional. Check legend against the ordered criteria. For choice and score inspect probabilities and confidence separately. Reject missing or extra answers, invalid keys, out-of-range probabilities, nonfinite values and malformed distributions. Use an agreed threshold or ask for review. A score cannot grant permission. Never log state, images or answer content. Report unsupported models and oversized requests, without automatic fallback to chat. Verify with synthetic examples per type before claiming readiness.

Read knowledge/apparat/inference/decision-generation/examples for all four synthetic request and response pairs. To cancel, use an available authorized Stop control and check the recorded result as described in knowledge/apparat/queues/recovery.

## knowledge/apparat/inference/decision-generation/examples
Compare synthetic noul, choice, score and combined tool inputs with provider requests and answers.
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

## knowledge/apparat/nodes/mesh
Reach a saved LAN worker from a phone through an authorized Linux peer on both networks.
First verify the registration and installation key using knowledge/apparat/nodes/claim-and-verify. On the intermediate peer, the owner opens Settings → Select network interfaces for Apparat to use. One selection per interface enables incoming connections and authenticated Apparat transit when saved. Keep only the networks you intend to use. Clearing all networks selects client-only operation. Upgrading preserves existing grants until an explicit save. If a save loses its reply, reconnect and choose Reload interfaces. Check the saved selection before editing again. A client-only phone can initiate requests. On the LAN side the worker needs an approved listener. No gateway selection or operating system forwarding is required.

If saved and alternate addresses fail, the console tries the saved IP on port 44571. For an active worker it can also resolve the saved device name and check up to four addresses on that port. Saving a new address requires the saved key and approved sign-in. After a failed TCP dial, a personal desktop relay can resolve its own saved worker name while locked. It verifies the worker key on private addresses at port 44571 without updating the registration. A dedicated relay requires an approved endpoint. Check its grant with the issuer after an IP change. After direct contact fails the console tries known neighbor identities. For up to 30 seconds, compatible neighbors with fewer relays and faster setup can get priority. A relay report confirms a path attempt only. Verify the final worker with a fresh read. A silent neighbor gets only a share of the setup time when alternatives are available. A shorter caller deadline can still interrupt the search. A hostname such as a MagicDNS name must resolve to a reachable listener. A peer can carry an encrypted session while the original device signs in to the final worker. Check for Connected via Apparat mesh and request a fresh read from the expected owner. A path cannot confer admin rights, register a new worker, change a vote or guarantee model availability. See knowledge/apparat/nodes/troubleshooting and knowledge/apparat/queues.

## knowledge/apparat/nodes/troubleshooting
Diagnose missing routes, stale status, identity rejection and unavailable owners in order.
Permanent removal without explicit administrator confirmation is forbidden. Temporary loss of contact gives no authority to change membership. Restore reachability before drawing conclusions about the worker.
Check the observation source and age. A ping proves only network reachability. Check that the console knows the peer's identity, its name resolves, Apparat is running with its device key available, and the incoming interface still has a transit grant. Older installations can be direct-only. Check the second hop from that peer to the worker, its approved interface and its active registration. Verify a fresh authorized project or inventory read. A supervised Linux relay can forward with its GUI closed and personal identity locked. Check the direct pairing or the destination worker’s signed directory for the requesting device. The visible Projects list retries temporary connection failures. Refresh checks immediately. If no path works, report coverage as unknown. Keep cached history. A paused or retired identity is excluded. On changed keys or denial, stop and verify with the owner before proceeding. Never bypass a pin, open a provider port or expand grants to cure a denial.

A worker response of HTTP 423 means participation is paused or could not be verified. Check Cluster → Devices and confirm the intended state with the administrator. A new login cannot resolve a pause. A pending pause alone does not prove that the worker has stopped. If an alternate address edit expired, reopen Worker settings → Alternate endpoint and check the latest address before making another change. Check the original receipt before retrying an interrupted write.

Use knowledge/apparat/inference/test-worker-readiness for a reachable worker with a failed runner. Use knowledge/apparat/queues/recovery for a missing owner or validator. Removing a worker permanently requires explicit administrator confirmation in Worker settings. History remains and later reuse requires setup from scratch. For temporary downtime an authorized administrator may pause the worker. Consult knowledge/apparat/nodes/mesh before changing network policy. Never retire an unreachable worker automatically.

## knowledge/apparat/queues
Identify the permitted pool, session home, queue owner and eligible executor.
Use the current Cluster pool and task views to check service grants, enabled devices and workload support. Resolve a task by pool, worker, task type and ID together. If a change in access closes the view, reopen it and check current authority before inspecting a result. The global chat session home handles intake. A project stays with its checkout owner. Choose a compatible model using knowledge/apparat/inference/model-selection. Submit once through the authorized operation. Follow the job ID, inspect status and retrieve the committed result. Report the executor only if confirmed by a receipt. A bridge carries traffic. It has no additional vote and cannot approve work. Use knowledge/apparat/queues/recovery after a disconnect.
The direct-hash-text worker API sends at most 4096 bytes to one explicitly enrolled peer. It cannot run a model or command. The original requester checks its job ID on the pinned owner. A cached status is only the last confirmed observation. The owner needs hash-text and the executor needs direct-hash-text in the same pool.
If either assignment disappears, the lease expires immediately. Discard any unfinished result. Older owners including 0.2.129 may fail to enforce expiration.
When the owner regains hash-text or the executor regains direct-hash-text, poll for a fresh lease on the original job. Keep the job ID, generate a new poll ID and verify that the fence increased before starting again.

## knowledge/apparat/queues/recovery
Report the last verified receipt and reconcile lost replies by the original job ID.
An offline owner leaves current progress unknown. If the last receipt was queued, report “Last confirmed queued. Current progress unknown.” Only a verified terminal receipt can establish completion.
If the reply to job A goes missing, look up A on reconnect. Submitting a new job B risks running the same work twice. A second route changes how to reach the owner. It does not change the job ID. For local hash tasks, an unlocked Linux worker can resume eligible queued work after restart without a requester. Allow a minute for an interrupted lease to expire. Check the original task ID on reconnect.
In Global chat, check the original conversation after a lost reply. Another local copy of a pending message cannot confirm worker receipt. Retrying the unchanged prompt in the same composer reuses its turn ID. An edited prompt is a different submission.
For a job stopped before any executor started, check its owner for the cancelled state. A running job can instead finish with a cancelled output. An unanswered Stop still needs confirmation.
Several workers may be waiting to confirm the same job. Check each named worker in Cluster Status. Even a reachable worker may still need the queued job before it can confirm. Recheck the same job after synchronization. A restarted executor can recover an existing client-owned attempt only after the required validators respond. Missing or conflicting votes can keep the job queued. If a required voter moves, refresh its address and verify the same identity. A replacement worker cannot confirm the original attempt. A worker running its own job checks membership again after restart, even if it already recorded ownership. A recovered job can wait for all active peers to check earlier claims. A peer may have a completion newer than the owner backup. Pausing the original executor does not cancel a completed job. Older workers can miss the receipt after membership changes. Preserve both copies and reconcile the original receipt after reconnection. Never restart a job on the strength of an old snapshot. If a saved queue position is ahead of the worker, keep the task ID and cursor. Ask the operator to check the active owner database and reconcile receipts. Never reset the cursor to hide a missing cancellation.
Record the original job ID and owner. Reconnect using knowledge/apparat/nodes/mesh and request the same job or session again. Transport acknowledgement, durable submission, claim, provider start and committed result are separate events. If the owner is offline, a required validator is missing or a replica is stale, report the last confirmed state. Do not duplicate a submission or change membership to force progress. For an uncertain start ask the operator to reconcile the receipt. Request cancellation only through an available authorized operation and verify the terminal state before reporting success. See knowledge/apparat/queues.

## knowledge/apparat/architecture
Check runtime capabilities and versions before advising an operator.
The published 0.1.x desktop GUI owns its runtime. Closing it can withdraw routes. A separate 0.1.x worker owns a different installation or runs while that GUI is stopped. The 0.2.1 design moves node ownership to a supervised daemon with local clients. Treat that change as experimental until the running release and installation prove support. See knowledge/apparat/architecture/daemon and knowledge/apparat/architecture/local-clients.

## knowledge/apparat/architecture/daemon
Distinguish a running daemon, a reachable service, an unlocked person and an eligible worker.
One process owns the database and node lock. Never remove the lock to bypass an active owner. A relay can perform no inference. A saved host can be unreachable. Check service state, device-key readiness, network grants, route freshness and an authenticated read separately. A locked OS credential requires normal system unlock. Do not generate a new identity to get around a locked key.

## knowledge/apparat/architecture/local-clients
Reconnect a local client safely after the service disappears.
A client connection never authorizes a new installation. Confirm installation identity, negotiated protocol and fresh session. Reopen subscriptions at the last applied revision or request a fresh snapshot. After an interrupted command, check its operation record before considering a retry. A lost reply alone cannot establish failure. Preserve safe drafts. Never repeat terminal input or approve a prompt on the operator’s behalf.

## knowledge/apparat/architecture/replication
Use the owner and latest authorized revision to resolve partial information.
Projects distinguishes workers with matching short names by their public fingerprints. Use the full owner and registration IDs for operations. A local catalog can contain cached rows while the owner is offline. Report the observed time, owner, missing sources and retry state. Refresh from the authorized host. Never copy a live database file between devices, infer a new owner from a timeout or revive a removed device from an old backup. Review knowledge/apparat/queues/recovery for work with unresolved receipts.

## knowledge/apparat/architecture/capabilities
Check which work a node can actually perform.
Hosting, replication, workload execution, voting, inference, personal access and transit are different permissions. Confirm model type, service readiness, pool eligibility, available resources and caller authorization before estimating placement. A permitted route carries traffic only. It cannot grant permission to execute or administer a task.

## knowledge/apparat/networking
Diagnose the selected interface, peer authentication and end-to-end reachability separately.
Use knowledge/apparat/networking/interfaces for hosting scope and knowledge/apparat/networking/tailscale for an off-LAN path. Follow knowledge/apparat/nodes/mesh for current operational details.

## knowledge/apparat/networking/interfaces
Select only the networks intended for incoming Apparat traffic.
Settings and first run share a network page. An explicit selection covers incoming Apparat and permitted transit. Existing narrower grants stay narrow until reviewed and saved. Client-only operation can still initiate outbound connections. Never infer public exposure or its absence from a saved host list. Inspect effective grants and bound addresses separately for Apparat and each provider.

For local diagnostics on a Linux desktop service or managed worker, the owner must explicitly allow loopback. The service account can run apparatd api-address to open the listener. The device public key stays available while locked. Protected reads require an owner-issued credential. In an unlocked personal Linux display, open Settings → Network interfaces → Review local API access. Confirm only on a private screen. Approval replaces the previous token. The token expires within five minutes, on lock or when the last personal session closes. Cancel preserves the previous token. Never request or display the token in chat. Disabling loopback closes the listener.

## knowledge/apparat/networking/tailscale
Prove a routed read when Wi-Fi cannot reach the destination.
An intermediate device needs an active tunnel, LAN access, approved Apparat grants, device credentials and a running compatible relay. On legacy GUI transit keep the GUI running and unlocked. On a qualified service check the device key and readiness before recommending a restart. Compare a known remote change with the phone result. Cached names or an online VPN peer alone do not prove reachability. Never expose provider ports to repair relay access.

## knowledge/apparat/networking/mesh
Check route evidence while preserving end-to-end authorization.
Use knowledge/apparat/nodes/mesh and knowledge/apparat/networking/troubleshooting. Prefer healthy direct paths, then permitted peers. A relay cannot pick a different project owner. Avoid manual gateways, ad hoc listeners or OS forwarding as substitutes for the approved mesh.

## knowledge/apparat/networking/troubleshooting
Diagnose incompatible inference, denied access and stale routes in Cluster Status.
If a worker shows Connected and Incompatible inference together, check the worker and console versions first. Update incompatible releases through the approved deployment process. Refresh Cluster Status and verify a fresh supported inference report before sending a job. Connected only confirms an inventory response.
An unknown host may lack fresh evidence. Retrying indicates a pending recovery attempt. Check network handoff, service readiness, current addresses, expected fingerprint, membership, sync and a live owner query. When only one relay exists its loss can isolate the remote network. Preserve results and reconcile by work ID after reconnection. Check relay participation. A saved pairing or previous success cannot restore a paused, joining or removed relay. Look for another authorized path.
Cluster Status shows Direct or Direct (alternate) for worker connections and Apparat mesh for relay connections. Via counts reported relays. Direct connections use zero. Sign-in ms measures the successful login path. A dash means unavailable. During retries these columns describe earlier success. Access denied requires a membership review. The warning survives restart. After access returns, wait for a fresh signed sync and check inventory again on each console. Older attached clients may lack these labels.

## knowledge/apparat/lifecycle
Distinguish inspection, inactive staging and successful activation.
Use only operations available in the installed version. The development Linux lifecycle tools distinguish signed staging, offline generation selection, supervised startup and live verification. A stopped schema 43 snapshot must be independently verified. An interrupted switch with intervening writes requires reconciliation. Staging does not install a service or complete an upgrade. Do not switch a live installation to experimental binaries.

## knowledge/apparat/lifecycle/verify
Check installation continuity without exposing secrets.
Compare installed and running versions, expected fingerprint, active root, service manager, protocol, schema, listener scope and a fresh permitted read. Metadata inspection alone cannot verify private-key access, database integrity or route availability. Record missing and pending checks explicitly. Development verify.py supports --offline-database only for a cleanly stopped schema 43 node. Never remove the lock, journal or WAL to make verification pass.

## knowledge/apparat/lifecycle/update
Preserve the signing lineage and running state.
Linux paired catalogs use a dedicated public trust anchor. Never trust a key supplied by an update or bypass a failed signature. Android requires the existing APK signer, same package and increasing version code. An unavailable OS update prompt or cancelled confirmation leaves the old installation in place. Never recommend uninstalling to resolve a signer mismatch.

## knowledge/apparat/lifecycle/backup
Take coordinated backups before an approved migration.
Identify the owning process, accepted work, user data, artifact references and external credential dependencies. Use the supported consistent backup operation. A raw copy of a live SQLite file can omit committed data. Verify an isolated restore and expected identity before changing the installation.

## knowledge/apparat/lifecycle/repair
Keep credentials, independent projects and model volumes intact.
Stop for incompatible roots, unexpected fingerprints, broken backups, a compromised signing key or unresolved work. Repair of a binary is distinct from replacing an identity. Review knowledge/apparat/lifecycle/recovery before any restore.

## knowledge/apparat/lifecycle/recovery
Recover from a failed or interrupted update.
Check which generation activated, whether any new writes were accepted, and whether trust or membership changed. A rollback that loses accepted work, reuses a counter or undoes a revocation is unsafe. Prefer forward repair and obtain an operator decision before destructive recovery. Never treat a damaged node as fresh.

## knowledge/apparat/installation
Choose the supported installation path for this device and release.
Check the installed version, OS account, installation root, current owner, identity fingerprint and service role first. A desktop with no inference can relay. Attaching a GUI never approves compute. On 0.1.x follow the published installation procedure. The 0.2.1 lifecycle tools are development tools until release qualification. Review knowledge/apparat/installation/first-run and knowledge/apparat/lifecycle/verify.

## knowledge/apparat/installation/desktop
Distinguish the published GUI from the supervised desktop design.
On 0.1.x the GUI process can own the only path to remote workers. Closing it can disconnect the phone. The development display attaches to a separately started local daemon. Its Local daemon section reports process and key state independently of remote reachability. A display-only connection cannot authorize worker changes. Verify an actual owner response with the window closed. If attachment fails, inspect the service and active root. Never start a second owner as a workaround. See knowledge/apparat/architecture/local-clients.

## knowledge/apparat/installation/headless
Prepare a worker or a non-compute node under its own OS account.
Check the OS user and privileges, existing installation, boot policy, key protection and available interfaces before setup. Retain the same device identity on adoption. For 0.1.x use knowledge/apparat/nodes/how-to-add-a-node. For each supported release, verify service readiness and the intended cluster role separately. A signature check cannot establish membership.

For standalone Linux terminal setup stop the service first. Under the service account, verify the runtime root before running apparatd identity-setup. Keep credentials in the terminal. Verify the reported key state as well as the exit code, especially on earlier builds that could return success while locked. If the key was saved but network selection failed, keep it. With owner approval run apparatd network-setup none on the same root for a first client-only selection. Existing selections win. Verify incoming and transit choices with apparatd api-list before starting. See knowledge/apparat/installation/first-run/linux for managed installations.

## knowledge/apparat/installation/inference-server
Enable compute only on an explicitly selected host.
Confirm model ownership, GPU inventory, memory limits and available storage. Review existing provider containers, model volumes, drivers and network bindings before changing anything. Preserve shared provider state. Check knowledge/apparat/inference/how-to-install-and-optimize-docker-ollama and knowledge/apparat/inference/test-worker-readiness. Record refused or untested configurations separately from measured capability.

## knowledge/apparat/installation/android
Keep package identity, protected storage and foreground lifecycle intact.
Use the in-app verified Android update and OS confirmation. Reopening a view must reuse the current installation. Home pauses automatic worker inventory checks, policy reconciliation and model watches. Return to the app and check the current receipt before retrying. A closed Activity, lost VPN or OS process eviction can interrupt access. Verify the same user and device identity, reauthorize protected operations through Android, refresh Projects and reconcile outstanding receipts. Never clear app data to repair a route. The client-only message concerns incoming listeners. Check knowledge/apparat/networking/tailscale for outbound routes.

## knowledge/apparat/installation/first-run
Determine whether this is a new identity, adoption or recovery.
Inspect existing roots and stop on ambiguity. Preserve credentials, OS references, database, artifacts, grants and independent working trees. Have the owner choose whether to create, join or restore. Never ask for a secret in chat. Choose interfaces explicitly, leave compute disabled unless requested, and verify one authorized operation before claiming readiness. Check knowledge/apparat/identity and knowledge/apparat/security.

## knowledge/apparat/identity
Verify the device and personal identity independently.
To receive an existing identity, choose Receive my identity from this device in discovery, compare the sender key and select Request my identity. On the enrolled Linux desktop open Cluster and check the alert above Add New Device. Check the name, operating system, address, full device key and purpose. Join as a relay grants scoped transit only. Approve an expected matching request within five minutes. Deny ends one attempt. Block device rejects future requests from that key on this installation. After expiry start a new request. For personal identity transfer enter the recovery password only on the receiving device. Verify Check my access against a saved worker. See knowledge/apparat/nodes/mesh for connection checks.
Compare the expected device fingerprint before and after a restart or migration. A changed key requires explicit review. A locked OS store can delay forwarding until login. Keep personal approvals unavailable while the person is locked. Pause is reversible. Removing a device requires confirmation, preserves historical records and requires setup from scratch if it returns. Never retire a host based on a timeout. See knowledge/apparat/nodes/troubleshooting.

## knowledge/apparat/security
Use the minimum authority required for each action.
A saved endpoint, peer visibility, local socket and valid package signature each prove different facts. Recheck membership, target, scope and operator approval before a consequential operation. Never paste credentials, client locators, raw model prompts or project contents into diagnostics. If access is revoked stop the action, discard stale views and obtain a fresh authorized read. See knowledge/apparat/architecture/capabilities.

## knowledge/apparat/projects
Use the checkout owner's current registration and approved working tree.
If the saved file changed, keep the draft and compare with the owner's current file. Review changes before choosing Keep draft against reviewed revision. Saving is a separate step. Save unconfirmed means the reply was lost and the edit may already have reached the checkout. Check the same file before retrying.
Select by host and checkout identity. Matching titles do not establish matching files. Refresh the repository list after remote changes. Distinguish local results from failed remote reads. Reconnect to the same owner and verify revision before overwriting an edit. A lost folder grant must be repaired through its OS picker. See knowledge/apparat/terminals for execution context.

## knowledge/apparat/tasks
Follow the original job through its queue, execution and result.
In project chat, Attach a run opens history for the selected checkout. Verify the run and conversation before sending. After denial recheck access before selecting again. A run reference is not evidence of a new execution.
For a project Task, Review task run focuses Run. Check Run history after a disconnect. Retry in the same review to reuse its ID. Reopening the Task starts a new review. If the configuration changed, review it again before starting new work.
For interrupted local output deletion, check the run state first. Deleted and expired runs stay in history. Normal owner startup retries cleanup and preserves output shared with a completed run. Remote output is read-only.
Record the accepted work ID and owner, inspect eligibility and permission, and follow the existing receipt after a disconnect. Never repeat an uncertain external effect. Cancellation can be requested without being confirmed. Check the resulting state and output at the authority before reporting success. See knowledge/apparat/queues/recovery.

## knowledge/apparat/ui
Find an available destination and preserve user input.
Use the visible command directory and resolve a destination again when activating it. Refresh changing host lists at the top. Conversation history keeps its own scrolling behavior. Project detail tabs preserve drafts when switching views. Cluster tables scroll horizontally within the table. A focused text field captures dictation exclusively. Hold PTT and drag to lock. Move up to lock locally and down to finish. Move left from the resting button to dictate into Global Planning and right to finish recording. Review the draft before using Send or Steer. Report unavailable actions and failed reads without guessing. Check knowledge/apparat/networking/troubleshooting for missing hosts.

## knowledge/apparat/architecture/local-clients/personal
Review a development Linux desktop attachment without exposing an identity.
With a daemon locator the ordinary Linux launch requests a personal client. A signed GUI matching the current release receives automatic client approval. Only unverified clients require explicit PID approval. Personal key unlock remains separate. A display session alone has no personal authority. The operator compares the PID with the process just launched and answers native prompts locally. Never request credentials in chat. A missing desktop session can prevent prompts even when the relay is healthy. A personal connection currently ends after 30 minutes, on disconnect or on identity loss. Save work first. An interrupted action may already have executed. Check authoritative state before retry. The last disconnect locks personal access while a permitted relay may remain available.

## knowledge/apparat/lifecycle/update/catalog
Distinguish candidate discovery from maintenance of the accepted Linux version.
A new candidate needs an unexpired signed catalog matching both programs. The service can revalidate an installed generation after catalog expiry only against its exact recorded digest. A changed catalog under the same version requires investigation. Never replace the trust anchor or change the clock to bypass verification. Offline selection still requires a stopped installation, verified recovery copy and separate service health checks.

## knowledge/apparat/installation/first-run/linux
Recognize the isolated interactive relay and unattended worker setup paths.
The development Linux installer accepts a version 1 first-run document only for a new node. Approval of unattended storage explicitly allows a fresh worker key under private filesystem permissions. Never use it to change an existing key. The installer requires a public owner fingerprint and exact network profile IDs. Empty grants mean no inbound access. A desktop setup requires local identity confirmation and saving the interface page even when empty. On interruption retain the setup receipt and repeat the same request. Confirm the original fingerprint and supervisor before claiming an online device. Managed workers and desktop relays use the same private attachment protocol. A working GUI does not prove cluster membership, model availability or an accepted inference result.

## knowledge/apparat/lifecycle/update/managed
Check voluntary exit, paired component selection and post-start health.
For the development 0.2.1 Linux installation only. Use the local Linux update coordinator for a managed daemon. A remote legacy update request records intent only. Confirm the active signed generation, matching service role, unlocked device, absence of personal sessions, healthy remaining routes and a private unused checkpoint destination. Close clients after saving work. Do not force-stop a busy worker or bypass a missing peer acknowledgement. Temporary transit loss requires explicit approval. After restart check the authenticated owner PID, role, version, original device fingerprint and listeners. Validate an authorized remote read and a completed job separately. A failed health check is a recovery incident. Preserve both generations, receipts and any new writes. Follow knowledge/apparat/lifecycle/recovery.

## knowledge/apparat/architecture/local-clients/authorization
Distinguish initial pairing, display access and personal approval.
A managed desktop opens the selected local installation. The daemon checks the kernel peer executable against the signed catalog or requests explicit process approval. A join-only session can receive an identity through the local pairing flow and cannot read projects. Reopen the client and authorize again after pairing. Closing the last personal connection locks the person. The device key and allowed transit can remain available. A locked OS store delays startup until the OS releases the key. Keep the existing protection.

## knowledge/apparat/installation/first-run/provider
Choose whether to attach a local provider or provision a dedicated container.
For the development 0.2.1 Linux installation only. Provider configuration is optional for fresh Linux workers. Omission skips provider provisioning. Existing mode checks the selected loopback Ollama version and model list without loading a model or changing its service. Verify external interface exposure separately. New docker-nvidia mode requires an approved immutable Ollama image digest, local Docker and all-GPU NVIDIA CDI access. It can download the image, creates a dedicated persistent model volume and starts a loopback-only container. It never grants a cluster interface, installs a driver or downloads weights. Stop if there is an unexpected volume, container identity or published port. Review the original setup receipt and retry the same selection. Check model readiness and full native context in Cluster separately. Model availability requires a live inventory. GPU execution requires actual placement evidence.

## knowledge/apparat/inference/model-distribution
Copy a verified package between workers and distinguish installation from runner readiness.
Wait for a peer's Checking source state to resolve before ordering a registry download. Copy uses verified model layers on the LAN. A successful transfer cannot prove runner compatibility. On trashcan0 Ollama 0.40.21 identified the exact Clef-2 GGUF as decision and vision, but its llama.cpp runner rejected the clef2 architecture. Check for a later successful inference before routing work there.
