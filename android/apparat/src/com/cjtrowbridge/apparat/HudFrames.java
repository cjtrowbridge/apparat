/*
 * Android UI-thread frame policy. Idle HUD views keep a periodic draw for
 * subscriptions and service progress. Interaction immediately restores vsync.
 */
package com.cjtrowbridge.apparat;

final class HudFrames {
    static final int SAMPLE_MS = 100;
    static final int QUIET_MS = 2000;
    private long until;
    private boolean visible;
    private boolean pressed;

    void resume(long now) {
        visible = true;
        input(now);
    }

    void pause() {
        visible = false;
        pressed = false;
    }

    void touch(long now, boolean down) {
        pressed = down;
        input(now);
    }

    void input(long now) {
        until = now + QUIET_MS;
    }

    boolean idle(long now, String tab, boolean editing, boolean saving) {
        return visible && !saving && !editing && !pressed && now >= until
                && tab != null && !tab.isEmpty() && !"stmpck".equals(tab);
    }
}
