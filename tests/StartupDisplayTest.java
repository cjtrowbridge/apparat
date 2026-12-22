/*
 * Exercise startup, cancellation and stale UI callbacks without Android or real keys.
 * Compare transitions with expected resume and pause events in order.
 */
package com.cjtrowbridge.apparat;

public final class StartupDisplayTest extends StartupDisplay {
    private boolean bound = true;
    private String events = "";

    @Override boolean current() {
        return bound;
    }

    @Override void change(boolean enabled) {
        events += enabled ? "+" : "-";
    }

    private static void check(String actions, String expected) {
        StartupDisplayTest display = new StartupDisplayTest();
        for (char action : actions.toCharArray()) {
            switch (action) {
                case 'R':
                    display.foreground(true);
                    break;
                case 'H':
                    display.foreground(false);
                    break;
                case 'T':
                    display.run();
                    break;
                case 'F':
                    display.setupFinished();
                    break;
                case 'X':
                    display.close();
                    break;
                case 'B':
                    display.bound = false;
                    break;
                default:
                    throw new AssertionError();
            }
        }
        if (!display.events.equals(expected)) {
            throw new AssertionError(actions + " produced " + display.events);
        }
    }

    private static void checkFrames() {
        HudFrames frames = new HudFrames();
        String tab = "projects";
        frames.resume(100);
        if (frames.idle(2099, tab, false, false) || !frames.idle(2100, tab, false, false)
                || frames.idle(3000, "stmpck", false, false)
                || frames.idle(3000, "", false, false)
                || frames.idle(3000, tab, true, false)
                || frames.idle(3000, tab, false, true)) {
            throw new AssertionError("Unexpected idle transition");
        }
        frames.touch(3100, true);
        if (frames.idle(7100, tab, false, false)) throw new AssertionError("Held input");
        frames.touch(7300, false);
        if (!frames.idle(9300, tab, false, false)) throw new AssertionError("Release");
        frames.input(9400);
        if (frames.idle(9500, tab, false, false)) throw new AssertionError("Key");
        frames.pause();
        if (frames.idle(15000, tab, false, false)) throw new AssertionError("Home");
        frames.resume(16000);
        if (frames.idle(16000, tab, false, false)) throw new AssertionError("Return");
    }

    public static void main(String[] args) {
        checkFrames();
        check("RRFTTX", "+-");
        check("RTTFX", "+-+-");
        check("RTHFRX", "+-+-");
        check("RHTRHRFX", "+-+-");
        check("RHTFXR", "+-");
        check("RTBFRX", "+-");
        check("RBTHFX", "+");
        check("TRFX", "+-");
        check("TFXRR", "");
        check("FTRHRX", "+-+-");
    }
}
