Linux API hosting uses the embedded linux.py helper invoked by linux_helper.go. It needs system Python 3, python-dbus, PyGObject, Avahi, iproute2 and NetworkManager. Settings uses an in-app selection modal with revision-checked interface snapshots. Missing dependencies leave hosting inactive. Grants in local_runtime identify an IPv4 LAN adapter, connection UUID, gateway hardware address and local IP. An unconfigured headless supervisor retries until a default-route profile has a hardware-backed interface and saves that single rule atomically. An existing policy, including an empty one, takes precedence. Run tests/discovery_test.py via unittest discovery to verify initialization and withdrawal. DHCP changes require a new grant. The listener binds to the exact device and address. Browse uses an explicitly selected interface and transient Avahi records. Verify with two devices and a denied interface.

- `linux.py`: Linux network grants and scoped HTTP.
- `linux_helper.go`: Embeds the Linux helper and creates cancellable commands.

- `browse.go`: Interface-selected IPv4 DNS-SD queries with expiring results for Windows and macOS browsers.

Headless responders notify the owner after a flushed API response wins the SQLite schedule claim. The existing supervisor forwards explicit local check requests. Only the daemon receives update events.
- `resolve.go`: Resolves the selected worker's DNS-SD port on the interface used for browsing before authentication.
- `reconnect.go`: Resolves a saved hostname on its previous local subnet when the last endpoint stops responding. The caller pins the existing worker fingerprint on every retry.

- `publish.py`: Publishes Linux worker discovery records. It is embedded with `linux.py`. A headless worker publishes its browse record until the durable worker_cluster row exists. It then withdraws that record and answers exact-name SRV and TXT lookups for saved clients on the same scoped listener. Restart reads the same claim state.
- `networks.py`: Embedded first-install worker interface selection and scoped Avahi browsing. Candidate names share one slot across IPv4 and IPv6 and disappear after the last matching removal. Test via BrowserTest in tests/discovery_test.py. Explicit names must exist, none disables hosting, and existing grants always win. Test via discovery_test.py. Explicit network-setup none does not enumerate profiles. This allows a terminal user to disable first-run hosting while network utilities are unavailable.

The supervisor starts ordinary Linux worker listeners on 44571. A separate explicit mesh_transit grant on an active profile selects a 44572 TLS forwarder to the private mesh.sock backend. No transit listener advertises through Avahi. A conflicting bind fails closed. Verify grant version conflicts and withdrawal with tests/discovery_test.py.

One selection per interface enables incoming connections and authenticated Apparat transit when saved. Keep only the networks you intend to use. Clearing all networks selects client-only operation. Upgrading preserves existing grants until an explicit save.

The experimental desktop supervisor only creates mesh listeners for the intersection of current incoming and transit grants. It skips default LAN selection, pairing and worker update processing. A missing interface or withdrawn grant must remove its listener. Recheck the negative cases before release.
- `transit_linux.go`: Enumerates active profile keys independently of the database. Requires both an assigned IPv4 address and successful device binding. Never falls back to a wildcard address.

In managed worker mode, the helper serves existing approved worker endpoints only. The daemon owns transit and package maintenance. A missing grant never selects a network automatically. Run FirstStartTest in tests/discovery_test.py to compare legacy headless and managed behavior.

- `browse_test.go`: feeds wire replies and elapsed time to the portable browser. Run the discovery package tests to verify malformed records, duplicate refresh, goodbye, the 128-name limit and expiration after sleep. Browse closes on cancellation and checks the selected address before repeating each query. A lost interface ends that search.

The Go resolver checks the selected local address before each attempt and before accepting an answer. Cancellation closes its UDP socket. PTR and SRV replies must come from port 5353 on the selected subnet. Only current, complete IN-class SRV answers for the requested name and target supply a port. Run `TestSavedNetwork`, `TestWorkerAnswer`, `TestBrowseCancellation` and `TestBrowseRecords` with the race detector. These use synthetic prefixes, wire messages and loopback. Check physical roaming separately.

TestDocumentedDiscovery packs the synthetic SRV line from the API guide and requires workerAnswer to accept it on the selected fixture network. TestWorkerAnswer checks expiration and rejected replies. Neither test sends multicast.

Linux CLI edits serialize the latest enabled set and its active transit subset in one SQLite transaction. A grant adds incoming access only. A revoke removes that key from both sets. After disable the next grant starts from the empty active set. The setup prompt checks again for a prior selection after acquiring the write lock. Test with FirstStartTest.test_rule_edit_scope and test_concurrent_setup_selection against temporary SQLite files. For operational checks see [single-rule changes](../../../docs/cluster-overlay.md#changing-one-linux-listener).

- `ingress.go`: Reject missing and wrong inbound interface indices before accepting a DNS-SD candidate. Decode the two Windows control header widths for packet information.
- `ingress_unix.go`: Request the receive interface through IPv4 socket control messages on non-Windows systems.
- `ingress_windows.go`: Request Winsock IP_PKTINFO and read the interface from the UDP control buffer.

Binding the source of a multicast query does not identify the adapter that received its unicast reply. The Go browser and saved-name resolver require a matching receive index, local prefix and UDP source port 5353. Missing metadata discards the answer. If the option cannot be enabled, discovery returns an error. Check the adapter and try again. Authentication still requires the saved fingerprint. Run the discovery package tests for overlapping subnets, loopback delivery and synthetic Winsock records. Linux Avahi and Android native NSD use separate paths.

A delayed Linux listener child rechecks the current grant before binding and before listening. A vanished profile or withdrawn rule stops startup. BootstrapTest in tests/discovery_test.py exercises both windows alongside the anonymous response contract.

- `overlap_linux_test.go`: TestOverlapLinks runs the real saved and explicit IPv4 discovery paths against two isolated virtual Ethernet peers using the same worker name and IP with different ports. On Linux with unprivileged user and network namespaces, veth, iproute2, Python 3 and unshare, run `APPARAT_TEST_PRIVATE_LINKS=1 python3 scripts/build_gate.py -- go test -race -count=1 -run '^TestOverlapLinks$' ./internal/adapters/discovery`. It creates only ephemeral links in a fresh network namespace. Denied namespace creation or an unavailable kernel module prevents this test. Default runs skip it. Results identify candidates only. The caller must still authenticate the worker.

The portable IPv4 browser and SRV resolver compare the original prefix length, address, device index and name before accepting a result. A changed mask invalidates the search even if the same worker still responds. Reopen the interface to obtain a new snapshot. TestOverlapLinks changes a private /24 to /28 under an active search and checks a stale and a fresh resolution. Its synthetic pause record makes one responder leave the multicast group before returning a last answer. A silent browse must cancel, the lookup must time out without a fallback, and the second link must still work. This exercises missing multicast delivery without changing the host firewall.
