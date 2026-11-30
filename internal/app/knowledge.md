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
3. From the Apparat repository on that workstation run `python3 scripts/install_worker.py HOST` once per authorized target. On a graphical workstation with ssh-askpass, OpenSSH prompts the operator directly to unlock the configured key. Run the installer and let the operator answer on that desktop. Never request the passphrase in chat. On a headless workstation the key must already be available to SSH. The installer checks the release digest, smoke-tests the binary, reserves the installing identity, installs the service and checks that it is active. Use the actual approved host-account terminal only if it is on that workstation and has the prerequisites. Otherwise guide the user to this exact step. See knowledge/apparat/terminals.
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
