/*
 * Verify Android candidate lifetime without a live network.
 * Uses the production registry with opaque service references.
 */
package com.cjtrowbridge.apparat;

public final class LanRecordsTest {
    public static void main(String[] args) {
        LanRecords<Object> hosts = new LanRecords<>();
        Object instance = new Object();
        hosts.found("bad host", instance);
        hosts.found(null, instance);
        hosts.found("h0", instance);
        long old = hosts.revision("h0");
        hosts.found("H0", new Object());
        if (hosts.get("h0") != instance || hosts.snapshot().size() != 1) throw new AssertionError();
        for (int i = 1; i <= 128; ++i) hosts.found("h"+i, instance);
        if (hosts.get("h128") != null || hosts.snapshot().size() != 128) throw new AssertionError();
        hosts.lost("H0");
        hosts.found("h0", instance);
        if (hosts.current("h0", old)) throw new AssertionError("stale callback after goodbye");
        long beforePause = hosts.revision("h0");
        hosts.clear();
        hosts.found("h0", instance);
        if (hosts.current("h0", beforePause) || !hosts.current("h0", hosts.revision("h0"))) {
            throw new AssertionError("network change or pause reused a lookup");
        }
    }
}
