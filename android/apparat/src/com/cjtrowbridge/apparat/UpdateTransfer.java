/*
 * Copies update bytes with bounded time, size and cancellation.
 * Uses injectable monotonic time for deterministic slow-transfer tests.
 */
package com.cjtrowbridge.apparat;

import java.io.InputStream;
import java.io.OutputStream;
import java.io.IOException;
import java.net.SocketTimeoutException;

final class UpdateTransfer {
    // One process shares latest.apk and its partial file. A paused request
    // keeps its writer slot until the worker has closed both files.
    static final class Handoff {
        private long foreground;
        private long next;
        private long active;
        private boolean cancelled;

        synchronized void resume(long owner) {
            if (owner != foreground && active != 0) cancelled = true;
            foreground = owner;
        }

        synchronized boolean pause(long owner) {
            if (foreground != owner || owner == 0) return false;
            foreground = 0;
            cancelled = true;
            return active != 0;
        }

        synchronized long begin(long owner) {
            if (foreground != owner || owner == 0 || active != 0) return 0;
            cancelled = false;
            active = ++next;
            return active;
        }

        synchronized boolean idle() {
            return active == 0;
        }

        synchronized boolean current(long request) {
            return request != 0 && active == request && !cancelled;
        }

        enum Result {
            STALE, CANCELLED, CURRENT
        }

        synchronized Result finish(long request) {
            if (request == 0 || active != request) return Result.STALE;
            active = 0;
            return cancelled ? Result.CANCELLED : Result.CURRENT;
        }
    }

    static final int READ_TIMEOUT_MS = 60000;
    static final long MAX_DURATION_MS = 15L * 60 * 1000;
    static final long MAX_BYTES = 128L * 1024 * 1024;

    interface State {
        long now();
        boolean cancelled();
        void progress(long received);
    }

    static final class Failure extends IOException {
        final String code;
        final long bytes;
        final long elapsed;

        Failure(String code, long bytes, long elapsed) {
            super(code);
            this.code = code;
            this.bytes = bytes;
            this.elapsed = elapsed;
        }
    }

    static void copy(InputStream input, OutputStream output, State state) throws IOException {
        long started = state.now();
        long total = 0;
        long lastReport = started;
        state.progress(0);
        byte[] buffer = new byte[64 * 1024];
        while (true) {
            check(state, started, total);
            int count;
            try {
                count = input.read(buffer);
            } catch (SocketTimeoutException error) {
                throw new Failure("unable_timeout", total, state.now() - started);
            }
            check(state, started, total);
            if (count == -1) {
                state.progress(total);
                return;
            }
            total += count;
            if (total > MAX_BYTES) {
                throw new Failure("unable_size", total, state.now() - started);
            }
            output.write(buffer, 0, count);
            long now = state.now();
            if (now - lastReport >= 250) {
                state.progress(total);
                lastReport = now;
            }
        }
    }

    private static void check(State state, long started, long total) throws Failure {
        long elapsed = state.now() - started;
        if (state.cancelled()) {
            throw new Failure("update_cancelled", total, elapsed);
        }
        if (elapsed > MAX_DURATION_MS) {
            throw new Failure("unable_timeout", total, elapsed);
        }
    }
}
