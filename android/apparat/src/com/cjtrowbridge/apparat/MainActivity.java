/*
 * Hosts the Android Ebitengine view and bounded APK-update UI.
 * Uses Android lifecycle and file APIs; application data remains on the device.
 */
package com.cjtrowbridge.apparat;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.provider.Settings;
import android.util.Log;
import android.view.Window;
import android.view.WindowManager;
import android.view.WindowInsetsController;
import android.view.View;
import android.widget.FrameLayout;
import android.widget.Toast;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

import go.Seq;
import com.cjtrowbridge.apparat.apparatmobile.Apparatmobile;

public class MainActivity extends Activity {
    private static final String TAG = "ApparatUpdate";
    private static final String UPDATE_URL = "https://raw.githubusercontent.com/cjtrowbridge/apparat/main/releases/android/arm64/apparat/latest.apk";
    private static final String UPDATE_AUTHORITY = "com.cjtrowbridge.apparat.update";
    private static final String APK_MIME_TYPE = "application/vnd.android.package-archive";
    private PromptGameView view;
    private ProjectDocuments documents;
    private DocumentEditor editor;
    private ActionVoice voice;
    LanBrowser lanBrowser;
    private NodeKeys nodeKeys;
    private final StartupDisplay display = new StartupDisplay() {
        @Override boolean current() {
            return binding != 0 && binding == currentBinding;
        }
        @Override void change(boolean enabled) {
            lanBrowser.foreground(enabled);
            Apparatmobile.setDisplayActive(enabled);
            if (enabled) {
                view.resumeGame();
            } else {
                Apparatmobile.suspendInput();
                view.suspendGame();
            }
        }
    };
    private File downloadedUpdate;
    private static final UpdateTransfer.Handoff updates = new UpdateTransfer.Handoff();
    private volatile boolean destroyed;
    private volatile HttpURLConnection activeConnection;
    private Thread updateThread;
    private static long currentBinding;
    private long binding;

    private static class UpdateHttpException extends Exception {
        UpdateHttpException() {
            super();
        }
    }

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        if (savedInstanceState != null) KeyDocuments.restore(savedInstanceState.getInt("nextKeyPicker"));
        Seq.setContext(getApplicationContext());
        requestWindowFeature(Window.FEATURE_NO_TITLE);
        getWindow().setFlags(WindowManager.LayoutParams.FLAG_FULLSCREEN, WindowManager.LayoutParams.FLAG_FULLSCREEN);
        String systemName = Settings.Global.getString(getContentResolver(), "device_name");
        Apparatmobile.setSystemDeviceName(systemName == null ? "" : systemName);
        if (!Apparatmobile.initialize(getFilesDir().getAbsolutePath(), PromptGameView.resizesForKeyboard())) {
            Log.e(TAG, "Local runtime initialization failed");
            Toast.makeText(this, "Apparat could not initialize its local data. See app diagnostics.", Toast.LENGTH_LONG).show();
            finish();
            return;
        }
        binding = ++currentBinding;
        view = new PromptGameView(this);
        view.setFocusable(true);
        view.setFocusableInTouchMode(true);
        FrameLayout content = new FrameLayout(this);
        int background = (int) Apparatmobile.backgroundARGB();
        content.setBackgroundColor(background);
        getWindow().setNavigationBarColor(background);
        if (Build.VERSION.SDK_INT >= 29) {
            getWindow().setNavigationBarContrastEnforced(false);
        }
        content.addView(view, new FrameLayout.LayoutParams(-1, -1));
        PromptGameView.fitKeyboard(this, content);
        setContentView(content);
        nodeKeys = new NodeKeys(this);
        view.postDelayed(display, StartupDisplay.GRACE_MS);
        voice = new ActionVoice(this);
        Apparatmobile.registerActionSpeech(voice);
        editor = new DocumentEditor(this);
        Apparatmobile.registerEditor(editor);
        documents = new ProjectDocuments(this);
        Apparatmobile.registerDocuments(documents);
        if (Build.VERSION.SDK_INT >= 30) {
            getWindow().getInsetsController().setSystemBarsAppearance(0,
                WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS);
        } else if (Build.VERSION.SDK_INT >= 26) {
            View decor = getWindow().getDecorView();
            decor.setSystemUiVisibility(decor.getSystemUiVisibility() & ~View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR);
        }
        content.requestApplyInsets();
        if (Build.VERSION.SDK_INT >= 33) {
            getOnBackInvokedDispatcher().registerOnBackInvokedCallback(
                android.window.OnBackInvokedDispatcher.PRIORITY_DEFAULT,
                new android.window.OnBackInvokedCallback() {
                    @Override
                    public void onBackInvoked() {
                        MainActivity.this.onBackPressed();
                    }
                });
        }
        lanBrowser = new LanBrowser(this);
        Apparatmobile.registerUpdater(new AndroidUpdater(this));
        Log.i(TAG, "Updater bridge registered");
        // Downloads and installer handoff require an explicit Update action.
    }

    @Override
    protected void onSaveInstanceState(Bundle state) {
        state.putInt("nextKeyPicker", KeyDocuments.checkpoint());
        super.onSaveInstanceState(state);
    }
    @Override
    protected void onActivityResult(int request, int result, Intent data) {
        super.onActivityResult(request,result,data);
        if (binding == currentBinding && nodeKeys != null) nodeKeys.documentResult(request,result==RESULT_OK && data!=null ? data.getData() : null);
        if (request == ProjectDocuments.CAPTURE_REQUEST && documents != null) documents.captureResult(result == RESULT_OK ? data : null);
        if (request == ProjectDocuments.REQUEST && documents != null) documents.result(result == RESULT_OK ? data : null);
    }

    @Override
    public void onBackPressed() {
        if (Apparatmobile.workspaceBackAvailable()) {
            Apparatmobile.workspaceBack();
            return;
        }
        if ("stmpck".equals(Apparatmobile.activeTab())) {
            Apparatmobile.arcadeBack();
            return;
        }
        if (view != null) {
            view.finishAfterSave(this);
        } else {
            finish();
        }
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (binding != 0 && binding == currentBinding) updates.resume(binding);
        if (nodeKeys != null) nodeKeys.start(display);
        display.foreground(true);
    }

    @Override
    protected void onPause() {
        if (updates.pause(binding) && updateThread != null) updateThread.interrupt();
        super.onPause();
        if (voice != null) voice.playMessage("");
        display.foreground(false);
    }

    @Override
    protected void onDestroy() {
        if (view != null) view.removeCallbacks(display);
        updates.pause(binding);
        display.close();
        if (nodeKeys!=null) nodeKeys.close();
        if (binding != 0 && binding == currentBinding) {
            if (isFinishing()) Apparatmobile.lockKeys();
            Apparatmobile.registerActionSpeech(null);
            Apparatmobile.registerEditor(null);
            Apparatmobile.registerDocuments(null);
            Apparatmobile.registerUpdater(null);
        }
        destroyed = true;
        if (voice != null) voice.close();
        if (editor != null) editor.close();
        HttpURLConnection connection = activeConnection;
        if (connection != null) {
            connection.disconnect();
        }
        if (updateThread != null) {
            updateThread.interrupt();
        }
        if(documents!=null) documents.closePicker();
        super.onDestroy();
    }

    void checkForUpdate() {
        final long request = updates.begin(binding);
        if (request == 0) {
            if (updates.idle()) reportUpdateStatus("update_cancelled");
            return;
        }
        reportUpdateStatus("connecting");
        updateThread = new Thread(new Runnable() {
            public void run() {
                String outcome = "unable_download";
                try {
                    outcome = fetchUpdate(request);
                } catch (Exception error) {
                    Log.w(TAG, "event=download_failed error=" + error.getClass().getSimpleName());
                } finally {
                    final String result = outcome;
                    runOnUiThread(new Runnable() {
                        public void run() {
                            finishUpdate(request, result);
                        }
                    });
                }
            }
        }, "apparat-update");
        updateThread.start();
    }

    private String fetchUpdate(long request) throws Exception {
        File apk;
        try {
            apk = downloadLatestApk(request);
        } catch (UpdateHttpException error) {
            return "unable_http";
        } catch (UpdateTransfer.Failure error) {
            Log.w(TAG, "event=download_failed reason=" + error.code + " bytes=" + error.bytes + " elapsed_ms=" + error.elapsed);
            return error.code;
        } catch (java.net.SocketTimeoutException error) {
            return "unable_timeout";
        } catch (java.io.IOException error) {
            Log.w(TAG, "event=download_failed error=" + error.getClass().getSimpleName());
            return "unable_network";
        }
        if (!updates.current(request)) return "update_cancelled";
        reportUpdateStatus("hashing");
        try {
            String installedHash = ApkHash.sha256(new File(getApplicationInfo().sourceDir));
            if (installedHash.equals(ApkHash.sha256(apk))) return "up_to_date";
            if (!updates.current(request)) return "update_cancelled";
            reportUpdateStatus("verifying");
            String rejection = AndroidUpdater.updateRejection(this, apk);
            if (rejection == null) downloadedUpdate = apk;
            else apk.delete();
            return rejection;
        } catch (Exception error) {
            apk.delete();
            return "unable_verification";
        }
    }

    private File downloadLatestApk(long request) throws Exception {
        File partial = new File(getCacheDir(), "latest.apk.part");
        File apk = new File(getCacheDir(), "latest.apk");
        HttpURLConnection connection = (HttpURLConnection) new URL(UPDATE_URL).openConnection();
        activeConnection = connection;
        boolean complete = false;
        try {
            connection.setUseCaches(false);
            connection.setRequestProperty("Accept-Encoding", "identity");
            connection.setConnectTimeout(15000);
            connection.setReadTimeout(UpdateTransfer.READ_TIMEOUT_MS);
            connection.setInstanceFollowRedirects(false);
            int status = connection.getResponseCode();
            if (status != 200) {
                throw new UpdateHttpException();
            }
            final long length = connection.getContentLength();
            try (InputStream in = connection.getInputStream();
                 FileOutputStream out = new FileOutputStream(partial)) {
                UpdateTransfer.copy(in, out, new UpdateTransfer.State() {
                    public void progress(long received) {
                        if (updates.current(request)) Apparatmobile.reportUpdateProgress(received, length);
                    }
                    public long now() {
                        return android.os.SystemClock.elapsedRealtime();
                    }
                    public boolean cancelled() {
                        return !updates.current(request) || Thread.currentThread().isInterrupted();
                    }
                });
                out.getFD().sync();
            }
            if (!partial.renameTo(apk)) {
                throw new java.io.IOException("cannot finalize download");
            }
            complete = true;
            return apk;
        } finally {
            connection.disconnect();
            activeConnection = null;
            if (!complete) {
                partial.delete();
            }
        }
    }

    private void finishUpdate(long request, String outcome) {
        UpdateTransfer.Handoff.Result result = updates.finish(request);
        if (result == UpdateTransfer.Handoff.Result.STALE) return;
        if (result == UpdateTransfer.Handoff.Result.CANCELLED || binding != currentBinding || destroyed || isFinishing()) {
            reportUpdateStatus("update_cancelled");
            return;
        }
        if ("up_to_date".equals(outcome)) {
            reportUpdateStatus(outcome);
            showToast("This download matches the installed APK.");
            return;
        }
        if (outcome != null) {
            reportUpdateFailure(outcome);
            return;
        }
        try {
            requestPermissionOrInstall();
        } catch (RuntimeException error) {
            reportUpdateStatus("unable_install");
        }
    }

    private void requestPermissionOrInstall() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O && !getPackageManager().canRequestPackageInstalls()) {
            reportUpdateStatus("permission_needed");
            showToast("Allow Apparat to install updates, then tap Update again.");
            Intent intent = new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES);
            intent.setData(Uri.parse("package:" + getPackageName()));
            startActivity(intent);
            return;
        }
        installDownloadedUpdate();
    }

    private void installDownloadedUpdate() {
        try {
            String rejection = downloadedUpdate == null ? "unable_verification" : AndroidUpdater.updateRejection(this, downloadedUpdate);
            if (rejection != null) {
                reportUpdateStatus(rejection);
                return;
            }
        } catch (Exception error) {
            reportUpdateStatus("unable_verification");
            return;
        }
        if (downloadedUpdate == null || !downloadedUpdate.exists()) {
            reportUpdateStatus("unable_install");
            showToast("No downloaded update is ready");
            return;
        }
        reportUpdateStatus("installing");
        Uri uri = Uri.parse("content://" + UPDATE_AUTHORITY + "/latest.apk");
        Intent intent = new Intent(Intent.ACTION_VIEW);
        intent.setDataAndType(uri, APK_MIME_TYPE);
        intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        try {
            startActivity(intent);
            reportUpdateStatus("installer_opened");
        } catch (Exception error) {
            reportUpdateStatus("unable_install");
            showToast("Unable to open the system installer.");
        }
    }

    private void reportUpdateFailure(String code) {
        reportUpdateStatus(code);
        showToast("Unable to check for updates. Check status in Settings for details.");
    }

    private void reportUpdateStatus(String message) {
        Log.i(TAG, "Update status: " + message);
        try {
            Apparatmobile.reportUpdateStatus(message);
        } catch (Exception error) {
            Log.w(TAG, "Could not report update status to HUD");
        }
    }

    private void showToast(final String message) {
        runOnUiThread(new Runnable() {
            public void run() {
                if (!destroyed && binding == currentBinding && !isFinishing() && hasWindowFocus())
                    Toast.makeText(MainActivity.this, message, Toast.LENGTH_LONG).show();
            }
        });
    }
}
