/*
 * Bind a single native recovery picker to its own setup answer.
 * NodeKeys serializes access. Only the next request number survives recreation.
 */
package com.cjtrowbridge.apparat;

import java.util.Arrays;

final class KeyDocuments {
    private static int next = 0x4000;
    private int code;
    private Object owner;
    private byte[] export;

    static synchronized int checkpoint() {
        return next;
    }

    static synchronized void restore(int saved) {
        next = Math.max(next, saved);
    }

    private static synchronized int reserve() {
        if (next > 0xffff) throw new IllegalStateException("Recovery picker request limit");
        return next++;
    }

    int begin(Object answer, byte[] data) {
        if (owner != null || answer == null) throw new IllegalStateException("Recovery picker busy");
        code = reserve();
        owner = answer;
        export = data;
        return code;
    }

    void cancel(Object answer) {
        if (owner != null && owner == answer) {
            owner = null;
            if (export != null) Arrays.fill(export, (byte) 0);
            export = null;
        }
    }

    static final class Result {
        final byte[] output;
        Result(byte[] data) {
            output = data;
        }
    }

    Result take(int request, Object answer) {
        if (owner == null || owner != answer || request != code) return null;
        Result result = new Result(export);
        owner = null;
        export = null;
        return result;
    }
}
