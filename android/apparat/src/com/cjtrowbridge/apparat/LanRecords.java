/*
 * Tracks transient DNS-SD candidates under the LanBrowser lock.
 * A later announcement of the same name gets a different lookup identity.
 */
package com.cjtrowbridge.apparat;

import java.util.TreeMap;
import java.util.regex.Pattern;

final class LanRecords<T> {
    private static final Pattern LABEL = Pattern.compile("[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?");
    private final TreeMap<String,T> names = new TreeMap<>(String.CASE_INSENSITIVE_ORDER);
    private final TreeMap<String,Long> revisions = new TreeMap<>(String.CASE_INSENSITIVE_ORDER);
    private long sequence;

    void found(String name, T value) {
        if (name == null || value == null || names.size() >= 128 ||
                !LABEL.matcher(name).matches() || names.containsKey(name)) return;
        names.put(name, value);
        revisions.put(name, ++sequence);
    }
    void lost(String name) {
        if (name == null) return;
        names.remove(name);
        revisions.remove(name);
    }
    void clear() {
        names.clear();
        revisions.clear();
    }
    T get(String name) {
        return names.get(name);
    }
    long revision(String name) {
        Long id = revisions.get(name);
        return id == null ? 0 : id;
    }
    boolean current(String name, long id) {
        return id != 0 && id == revision(name);
    }
    TreeMap<String,Long> snapshot() {
        return new TreeMap<>(revisions);
    }
}
