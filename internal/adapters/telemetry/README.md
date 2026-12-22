# Workspace telemetry

capture.go records allowlisted operation names, monotonic durations, byte counts and returned rows in a 1,024-observation ring. Snapshots count overwritten observations. Capture files have a schema/build/role header followed by one JSON object per line. Export creates a private partial file and renames the completed capture. ReadPage checks the file identity and record boundary and returns up to 24 whole lines within 512 KiB. TestCapturePageBoundaries and TestCaptureByteLimit cover long headers, malformed offsets and exact page endings. SQLite is independent of capture storage.

- `capture.go`: Retains a fixed ring of payload-free workspace observations.

- `capture_test.go`: Verifies bounded storage, redaction, capture failure and the exported record format.
