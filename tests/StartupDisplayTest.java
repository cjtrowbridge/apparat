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

    public static void main(String[] args) {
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
