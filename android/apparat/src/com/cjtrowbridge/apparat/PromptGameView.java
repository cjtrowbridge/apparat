/*
 * Routes printable key events in the global canvas editor through the game's
 * hardware keyboard path. Software keyboards compose through the engine IME.
 */
package com.cjtrowbridge.apparat;

import android.app.Activity;
import android.content.Context;
import android.os.SystemClock;
import android.os.Build;
import android.view.KeyEvent;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowManager;
import android.widget.EditText;
import android.widget.FrameLayout;
import com.cjtrowbridge.apparat.apparatmobile.Apparatmobile;
import com.cjtrowbridge.apparat.apparatmobile.EbitenView;

final class PromptGameView extends EbitenView {
    private final android.util.SparseBooleanArray shortcutKeys = new android.util.SparseBooleanArray();

    private boolean finishing;

    // A recreated GLSurfaceView needs the saved atlas to avoid a process exit.
    // Allow the renderer to finish the copy without blocking the Activity thread.
    void finishAfterSave(final Activity activity) {
        if (finishing) return;
        finishing = true;
        final long deadline = SystemClock.uptimeMillis() + 1500;
        saveGPUResources();
        post(new Runnable() {
            @Override public void run() {
                if (activity.isDestroyed() || activity.isFinishing()) return;
                if (areGPUResourcesSaved() || SystemClock.uptimeMillis() >= deadline) {
                    activity.finish();
                    return;
                }
                postDelayed(this, 16);
            }
        });
    }

    PromptGameView(Context context) {
        super(context);
    }

    @Override public boolean dispatchKeyEventPreIme(KeyEvent event) {
        int key = event.getKeyCode();
        boolean editingShortcut = (event.isCtrlPressed() || event.isMetaPressed()) &&
                (key == KeyEvent.KEYCODE_A || key == KeyEvent.KEYCODE_C ||
                 key == KeyEvent.KEYCODE_X || key == KeyEvent.KEYCODE_V);
        // The hidden canvas EditText would otherwise apply the same paste a
        // second time through the IME. Native dialog fields own their own keys.
        if (event.getAction() == KeyEvent.ACTION_UP && shortcutKeys.get(key)) {
            shortcutKeys.delete(key);
            return onKeyUp(key, event);
        }
        if (findFocus() instanceof EditText && editingShortcut) {
            if (event.getAction() == KeyEvent.ACTION_DOWN) {
                shortcutKeys.put(key, true);
                return event.getRepeatCount() > 0 || onKeyDown(key, event);
            }
        }
        int character = event.getUnicodeChar();
        if (findFocus() instanceof EditText && character >= ' ' &&
                Character.isValidCodePoint(character) && !event.isCtrlPressed() &&
                !event.isAltPressed() && !event.isMetaPressed() &&
                "global-agentic-session".equals(Apparatmobile.activeTab())) {
            // EbitenView forwards these events to the canvas. Delivering the
            // same characters to EditText would also generate IME commits.
            if (event.getAction() == KeyEvent.ACTION_DOWN && event.getRepeatCount() == 0) {
                return onKeyDown(event.getKeyCode(), event);
            }
            if (event.getAction() == KeyEvent.ACTION_UP) {
                return onKeyUp(event.getKeyCode(), event);
            }
        }
        return super.dispatchKeyEventPreIme(event);
    }

    static boolean resizesForKeyboard() {
        return Build.VERSION.SDK_INT >= 30;
    }

    static void fitKeyboard(MainActivity activity, FrameLayout content) {
        if (!resizesForKeyboard()) return;
        activity.getWindow().setDecorFitsSystemWindows(false);
        activity.getWindow().setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_ADJUST_NOTHING);
        content.setOnApplyWindowInsetsListener(new View.OnApplyWindowInsetsListener() {
            @Override public WindowInsets onApplyWindowInsets(View target, WindowInsets insets) {
                int types = WindowInsets.Type.ime() | WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout();
                android.graphics.Insets safe = insets.getInsets(types);
                target.setPadding(safe.left, safe.top, safe.right, safe.bottom);
                return insets;
            }
        });
    }
}
