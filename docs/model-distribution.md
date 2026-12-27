# Copying models within a cluster

Open Cluster, then Text Generation or Decision Generation. In Models by Host, choose the cell under the **destination**. Compare the host name and fingerprint before selecting Copy.

* **Copy** starts immediately. Starting copy, percentage, cancellation and errors appear in the destination cell. If the worker reports another setup in progress, wait for it to finish. If confirmation is lost, refresh before retrying. The destination pulls from a worker on the LAN. It can finish after the GUI closes. A lost source stops the copy. No registry fallback occurs.
* **Download** requests a separate internet transfer through the destination's Ollama. If you expected Copy, go back and check the source first. Avoid simultaneous downloads while waiting for a source to become available. There is no cluster-wide lock for independent registry orders yet.
* **Cancel setup** acts immediately on the displayed attempt. Cancellation cannot undo a completed provider operation. A partial copy can reuse full blocks on an explicit retry. If import succeeded but context setup or inference failed, inspect the local tag and runner before taking further action. Apparat never removes an existing tag to retry.
* Percentages measure component bytes, including reused data. Registry totals can change as layers are discovered. Import and verification follow copying. Even 100% copied does not mean Ready. Confirm a successful result on the intended executor and check its pool permissions.

Cluster Status, the inference tables and text model details show measured rates only for a model in a current inventory. After two minutes without a new observation, during a retry or after a provider error, refresh the worker inventory before comparing rates. Recommended tags may still appear. Historical measurements and old aliases alone cannot establish current installation. An authorized client can still see the last reported transfer progress.

The administrator initiates setup. Authorized observers follow the destination's persisted state via authenticated worker status. Other active workers poll for changes and retain newer revisions in SQLite. Last seen progress is historical when offline. Interrupted and Cancelled can retain the last observed percentage. An expired worker session triggers one fresh inventory read during the same poll. An explicit denial suppresses cached details. Restart interrupts unfinished work. The next explicit Copy rechecks the package and resumes partial files. The latest attempt per destination and tag replaces the preceding summary. A replica cannot take over a job.

## Preparing a source

Use [the catalog](../internal/domain/model_setup.go) and the [pinned package list](../internal/adapters/modelstore/packages.json). Text recommendations are qwen4:35b-a3b-q4_K_M, qwen3.8:27b and qwen3.5:4b. Decision recommendations are laya:latest, clef:latest, nemotron-3.5-decision:latest and hf.co/ggml-org/Clef-2-GGUF:Q4_K_M. The [Clef-2 Q4_K_M file](https://huggingface.co/ggml-org/Clef-2-GGUF/blob/main/Clef-2-Q4_K_M.gguf) has SHA-256 `3ec0af46ba4bec685f87e26980a3a3e76504f415673ad13d8318d78de63ea66b`. A similar tag from another repository can contain different weights.

Use only packages you may redistribute to the members of this cluster. A worker offers complete matching packages in its private cache or its readable local Ollama blob directory. The daemon checks APPARAT_OLLAMA_BLOBS, otherwise /run/apparat-models/UID/blobs and the blobs subdirectory of OLLAMA_MODELS or the default user and system Ollama model directories. Point it only at a trusted local directory. Copied packages can serve subsequent copies. Private caches remain after removing an Ollama tag. Stop sharing by removing access to the source directory and copies from the cache while the worker is stopped.

For the standard Docker named volume, install a read-only view once on each worker. Replace cj with the daemon account.

```sh
sudo python3 -I scripts/model_access.py --user cj --install
sudo python3 -I scripts/model_access.py --user cj
```

This enables a systemd mount of only models/blobs. The account can read all blobs locally. The API only serves independently pinned components. No Ollama credentials, Docker socket access, provider restart or second source cache is needed. Use only a trusted daemon account with a private primary group. See [script requirements and removal](../scripts/README.md). A new mount is discovered on the next scan. The daemon recognizes [installed revisions](../internal/adapters/modelstore/installed.json) by the full inventory digest, including native-context variants. Source unavailable indicates an installed tag with no verified offer. Check permissions, version and component hashes before changing anything. Do not substitute a different file under the same name.

If a custom Docker layout prevents direct access, an operator may optionally seed the cache. From a trusted checkout on that host, run the following with the actual container name and approved tag. Use Python 3.11+ and the existing container operator account. Keep Docker access away from the daemon.

```sh
python3 scripts/model_seed.py --container ollama --allow-metadata laya:latest
```

Omit --allow-metadata for strictly offline seeding. It permits missing small config, parameter, template and license components under the size cap. Weight and projector files must already exist locally. Supply --cache pointing at the worker's cache/model-blobs if using a custom runtime root. Budget space for separate verified and provider copies. Wait for the next scan (one minute plus hashing time), then refresh Cluster. A changed registry digest, missing metadata, stale inventory, old worker, pause or different cluster can prevent Copy.

## Transport and verification

Workers use the existing authenticated inference listener. Model bytes stay on the direct connection between workers. No new incoming port, remote Ollama access or OS forwarding is required. Both workers must have direct private addresses on eligible interfaces. Routed control traffic can still initiate or monitor a copy. The LAN check uses advertised address and local subnet membership. An overlapping VPN address can require operator network policy.

The embedded manifest descriptors fix the permitted components. A peer cannot supply arbitrary locations or revise a pin. The source verifies files before advertising. The recipient checks aligned lengths, SHA-256 and size before atomic promotion into its cache. It sends verified GGUF files and package metadata to loopback Ollama. The local manifest can differ after native context setup. Preserve the source manifest identifier separately. Memory, provider version and architecture support can still prevent execution.

A Linux receiver permits one incoming package at a time. Before reading the next component over the LAN, it reserves the unfinished part of that file on the staging filesystem with fallocate and keeps the logical length unchanged. A second receiver cannot write the same store concurrently. A short write or interruption leaves only complete blocks eligible for resume. On normal cancellation the worker attempts to free unused reserved blocks. The whole file must pass its digest check before publication.

**Insufficient disk** can mean a volume capacity or account quota limit. **Cannot reserve staging space** means the staging filesystem or its policy refused the reservation. Check Linux fallocate support and space on both the staging and Ollama volumes before retrying. The provider uses its own storage. The worker budgets for a transient copy but cannot reserve space inside another service’s volume. A hard stop may retain unused allocation in a partial file until retry. Do not delete live staging files.

After local import a separate verified provider file allows deletion of the newly received large staging file. Pre-existing cache files remain. Reserve space for both copies during setup.

Run TestModelPendingWithdrawal, TestModelProgressRecovery, TestModelStagingPressure, TestModelActionInline, TestInstalledPackageView, TestInstalledPackagePins, TestPeerTransfer, TestPeerModelEndpoint, TestRegistryProgress, TestTransferReplicaAndMaintenance and TestRecommendedMatrix through the build gate. For live acceptance observe a missing cell, cancel mid-copy, compare observer state, retry to Ready, inspect the provider context and submit a synthetic decision. Leave another worker missing that tag for a second operator. See the [execution plan](../plans/current/2026-12-18-10-41-36_cluster-model-distribution.md).

### Startup and runner checks

At startup the source checks smaller packages first. **Checking source** means the files are present and integrity checks are running. Wait for Copy. An installed but unverified tag suppresses an automatic switch to Download. A complete verified source takes precedence over any pending checks. TestPeerTransfer and TestRecommendedMatrix cover both transitions.

On December 18 the exact Clef-2 Q4_K_M manifest 7bc019d806ea9d3278de3a24bbeefea84362b4e4c336f8b0c2a1415a84ee2796 and all five components verified on trashcan0. Ollama 0.40.21 recognized decision and vision, but the local llama.cpp runner rejected architecture clef2. The local tag now has a separately staged native default of 1,048,576 instead of 130,000. This does not establish runner support. Keep the original cached package for sharing.

On the R720 V100, the original clef:latest copied all 20,163,365,656 bytes and imported with the native 262,144-token context. Its synthetic System One check failed. The local Ollama runner requested a 5,186,326,757,472-byte compute buffer and returned HTTP 500. Repeating the same tiny question directly reproduced the failure. This is a runner allocation failure after transfer. Preserve the native default and investigate runner compatibility before routing work there.

### Why Clef can fail when Qwen works

The V100 reports a 262,144-token architecture maximum for both qwen3.8:27b and clef:latest. [Two V100 hosts](../journal/2026-12-27.md#qwen-placement-on-both-r720-workers) loaded the requested 4,096-token text window for Qwen entirely in VRAM. Check the running context before assuming the larger window fits. The original [Cloudflare Clef](https://huggingface.co/Cloudflare/clef) adds a decision head to Qwen3.8-27B. It is distinct from Clef-2. In [Ollama 0.40.21](https://github.com/ollama/ollama/blob/v0.40.21/llm/llama_server.go#L87-L104), a positive decision.block_count makes the runner set the physical batch to the entire effective context. These heads process the full prompt without a KV cache. The V100 launched llama-server twice with `-c 262144 -b 262144 -ub 262144`, including a retry with the projector on CPU. A one-question loopback request reproduced the same allocation failure. The model, projector and parameter digests matched trashcan0. A different local manifest digest by itself does not indicate damaged weights.

Model context capacity, the configured default and the batch the runner actually reserves are distinct. A smaller num_batch setting alone cannot override this decision path. Preserve the operator's native default. An explicitly authorized smaller effective context or a runner with different allocation behavior would need its own qualification. Never send arbitrary text completion options to System One.

### Text model recovery

A verified Qwen configuration can declare renderer and parser names. The importer must preserve both, including cases where those names differ. An import that loses them can pass a hash check while changing how generated reasoning is handled. A failed text copy can offer Copy again for its original source and package. The worker rechecks the failed receipt and current local digest before reimport. Existing verified components are reused. A replacement by the operator or a successful check removes retry eligibility. No Ready cell offers a verify action.

For a local provider file already verified against the approved digest, Apparat uses Ollama HEAD to check presence before uploading. A present file needs no second upload. A missing file uses the normal verified upload. Errors in blob handling, creation, metadata or admission stay in the cell. A retry after failed reimport still requires the exact provider digest, original source and package.

## Recovery after a lost acknowledgement

Refresh Models by Host on the destination. A disconnected console displays last-seen progress without offering cancellation. If you pressed Cancel setup just before losing contact, the destination may still be working. After reconnection, Cancelling… indicates a pending request. Only Cancelled confirms the outcome. Losing administrator access or removing the worker clears the local request indicator. After the worker restarts, check for Interrupted. Only start a replacement after checking the worker, package and source. A previous Cancel setup selection or a stale download confirmation expires when the attempt changes. A client cannot reuse another client's setup ID to change the transfer. See the [worker protocol](api.md) for conflict handling.

TestMeshModelRetry compares two independently routed consoles against an isolated destination during download, interruption, retry and cancellation. Both clients follow live inference notifications and reconnect after listener shutdown. The test checks their in-memory progress and durable replicas against the destination without feeding status replies into the clients. TestModelProgressRecovery renders these states separately at phone and desktop widths. The synthetic registry supplies progress only. No weights are installed by these tests. The destination watches for a committed administrator downgrade, device revocation or destination pause from admission through completion. It also checks current permission once a second during setup and again at completion. Restoring access does not resume an old request. Refresh the destination before starting a new attempt. TestModelAccessWithdrawal demotes a secondary administrator on an isolated worker and restores access before dispatch and during a stalled download. An idle registry stream must stop without receiving another progress update. Access withdrawn does not imply a provider change was reversed.

After a lost reply, refresh the destination. On current clients and workers, resubmitting the same Copy or Download from an unchanged row preserves the original attempt. Repeating that request after cancellation cannot requeue it. To start again explicitly, use the refreshed cancelled row. If another device changed the setup, review the new source and progress first. Older services can assign fresh IDs and older workers may lack the check for superseded attempts. See [model transfers](api.md#model-transfers).

### Reading an attempt

Read the destination cell for the recorded source, completed bytes and total when the worker reports valid counts. A registry may report one layer at a time. LAN peer means the recorded source is no longer identifiable from the visible workers. A retry may use a different peer. Last seen marks a saved report. Busy refers to the worker's current job and can appear above an earlier cancellation. Cancelled confirms the attempt stopped. Partial files may remain for reuse, so the count can differ from allocated storage.

In the [physical restart check](../journal/2026-12-25.md#physical-transfer-restart-and-cancellation-on-02107) the Pixel and Linux display observed interruption, retry and cancellation automatically. The older builds displayed percentages without exact counts. TestMatrixAttemptDetails covers the read-only details and withdrawal in isolation.

[Signed Pixel counters](../journal/2026-12-26.md#signed-pixel-transfer-counters) matched the cancellation stored on all four nodes. Compare the displayed progress with the destination record. Disk allocation and partial file length measure different quantities.
