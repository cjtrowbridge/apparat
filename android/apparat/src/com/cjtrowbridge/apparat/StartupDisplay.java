/*
 * Coordinate Activity visibility and the first native identity workflow on the
 * UI thread. The initial grace period permits the first frame to be drawn.
 * Only this binding can resume a suspended renderer or its peer observations.
 */
package com.cjtrowbridge.apparat;

abstract class StartupDisplay implements Runnable {
    static final int GRACE_MS = 2000;
    private boolean foreground;
    private boolean elapsed;
    private boolean finished;
    private boolean active;
    private boolean closed;

    abstract boolean current();
    abstract void change(boolean enabled);

    final void foreground(boolean visible) {
        foreground = visible;
        reconcile();
    }

    // Posted once by the Activity after attaching the surface.
    @Override public final void run() {
        elapsed = true;
        reconcile();
    }

    final void setupFinished() {
        finished = true;
        reconcile();
    }

    final void close() {
        foreground(false);
        closed = true;
    }

    private void reconcile() {
        if (closed || !current()) return;
        boolean show = foreground && (finished || !elapsed);
        if (active == show) return;
        active = show;
        change(show);
    }
}
