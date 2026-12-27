# Local model distribution

packages.json pins public registry manifests, including the raw upstream digest and each content descriptor. Update from the exact catalog tag only after reviewing license, layer types, runner compatibility and independent SHA-256. Never accept metadata supplied by a peer as a new pin.

- `store.go`: Indexes the node's private model-blobs cache and a configured local read-only Ollama blob directory. Only verified files can be offered. A missing source, modified file or invalid offset fails closed.
- `transfer.go`: Resumes by digest, verifies whole files and keeps complete layers for reuse.
- `import.go`: Uploads verified GGUF components to the local Ollama API and constructs the package without a registry pull. See the tests for corruption, bounds and import behavior and scripts/model_seed.py for Docker sources.
- `store_test.go`: Exercises bounded reads, integrity, cancelled partial reuse and Ollama import in isolation.

ScanOffers inspects file sizes, announces pending packages and verifies small packages first. TestPeerTransfer checks that a pending package cannot serve as a verified offer.

- `installed.go`: Selects installed revisions by digest, keeps the precise component identity across hops and releases newly staged large files only after independent verification in a separate provider directory.
- `installed.json`: Additional approved public package snapshots for native context variants and alternate quantizations. The exact local manifest digest must match the descriptor key. Review layer hashes, licenses and the installed tag before extending this file.

Import reads renderer and parser from the verified configuration only. TestPeerTransfer checks distinct renderer and parser names and rejects copying unrelated configuration into the create request.

- `reserve_linux.go`: Reserves the unfinished extent with KEEP_SIZE before peer fetch. The partial file length remains the resume marker. On interruption, release unfilled allocation where supported. Disk and quota failures stop the copy. Unsupported reservation fails closed.
- `reserve_other.go`: Keeps portable store tests independent of Linux worker disk allocation. No native reservation is claimed outside Linux.
- `reserve_linux_test.go`: TestModelStagingPressure injects disk and quota errors, checks real file allocation and length, rejects a concurrent receiver, resumes one remaining range and retries a local import after permission loss. Run on a Linux filesystem supporting fallocate and loopback.

For real ENOSPC coverage, set `APPARAT_TEST_STAGING_TMPFS` only to a fresh, private 3 MiB tmpfs and run TestModelStagingPressure through the build gate. The test checks filesystem type and size, creates its own temporary directory, leaves one page available during resume and deletes its temporary data. It fails if the partial advances, a fetch starts under pressure, or restart repeats a verified block. Omit the variable for the standard injected failure suite.

For the optional provider side of TestModelStagingPressure, run the gated Linux race test binary in a disposable network namespace with only loopback. Start an isolated Ollama on 127.0.0.1 port 17341 with an empty private 4 MiB tmpfs for OLLAMA_MODELS. Set APPARAT_TEST_OLLAMA_TMPFS to that same path for the test. Keep the staging cache outside this volume. Use a new provider root for every run. The test temporarily uses 3 MiB of padding, requires ErrBlobImport without a published blob, reopens verified staging and retries without fetching. It denies creation after upload and checks the exact synthetic bytes in the provider store. A missing provider, different blob layout or retained partial allocation can fail the retry. Stop the disposable process and discard its namespace afterward. Never point this at a live provider.
