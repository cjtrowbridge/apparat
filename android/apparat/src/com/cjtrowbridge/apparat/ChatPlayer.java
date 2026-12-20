/*
 * Serializes offline message synthesis and streams mono float PCM to Android.
 * A replacement invalidates older work, including outstanding model loads.
 */
package com.cjtrowbridge.apparat;

import android.content.res.AssetManager;
import android.media.*;
import android.os.SystemClock;
import android.util.Log;
import android.widget.Toast;
import java.util.concurrent.*;

final class ChatPlayer {
    private final MainActivity host;
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private volatile Request current;
    private PocketModel model;

    ChatPlayer(MainActivity activity) {
        host = activity;
    }
    boolean playing() {
        return current != null;
    }
    synchronized void play(String text) {
        Request old = current;
        current = null;
        if (old != null) old.silence();
        if (!text.isEmpty() && !worker.isShutdown()) {
            current = new Request(text);
            worker.execute(current);
        }
    }
    synchronized void close() {
        play("");
        worker.execute(new Runnable() {
            public void run() {
                if (model != null) model.close();
            }
        });
        worker.shutdown();
    }
    private final class Request implements Runnable, PocketModel.Sink {
        private final String message;
        private final long start = SystemClock.elapsedRealtime();
        private AudioTrack track;
        private int written;
        Request(String text) {
            message = text;
        }
        public boolean active() {
            return current == this;
        }
        synchronized void silence() {
            if (track != null && track.getState() == AudioTrack.STATE_INITIALIZED) {
                track.pause();
                track.flush();
            }
        }
        public void write(float[] pcm) throws Exception {
            int offset = 0;
            while (offset < pcm.length && active()) {
                int count;
                synchronized (this) {
                    if (!active()) return;
                    count = track.write(pcm, offset, pcm.length - offset, AudioTrack.WRITE_NON_BLOCKING);
                    if (count < 0) throw new IllegalStateException();
                    if (written == 0 && count > 0) {
                        track.play();
                        Log.i("ApparatSpeech", "component=chat event=first_pcm elapsed_ms=" +
                            (SystemClock.elapsedRealtime() - start));
                    }
                    written += count;
                }
                offset += count;
                if (count == 0) Thread.sleep(5);
            }
        }
        public void run() {
            if (!active()) return;
            try {
                if (model == null) model = new PocketModel(host.getAssets());
                if (!active()) return;
                int min = AudioTrack.getMinBufferSize(24000, AudioFormat.CHANNEL_OUT_MONO, AudioFormat.ENCODING_PCM_FLOAT);
                track = new AudioTrack(AudioManager.STREAM_MUSIC, 24000, AudioFormat.CHANNEL_OUT_MONO,
                    AudioFormat.ENCODING_PCM_FLOAT, Math.max(min, 30720), AudioTrack.MODE_STREAM);
                String rest = message.replaceAll("\\s+", " ").trim();
                while (active() && !rest.isEmpty()) {
                    int end = Math.min(200, rest.length());
                    if (end < rest.length()) {
                        int space = rest.lastIndexOf(' ', end);
                        if (space > 0) end = space;
                        else if (Character.isHighSurrogate(rest.charAt(end-1))) end--;
                    }
                    String part = rest.substring(0, end);
                    rest = rest.substring(end).trim();
                    if (!part.matches(".*[.!?]$")) part += ".";
                    model.speak(part, this);
                }
                while (active() && track.getPlaybackHeadPosition() < written) Thread.sleep(10);
                if (active()) Log.i("ApparatSpeech", "component=chat event=finished elapsed_ms=" +
                    (SystemClock.elapsedRealtime() - start) + " audio_ms=" + written/24 +
                    " underruns=" + (android.os.Build.VERSION.SDK_INT >= 24 ? track.getUnderrunCount() : -1));
            } catch (Exception | LinkageError failure) {
                if (active()) {
                    StackTraceElement[] frames = failure.getStackTrace();
                    Log.e("ApparatSpeech", "component=chat event=failed error=" + failure.getClass().getSimpleName()
                        + " at=" + (frames.length == 0 ? "unknown" : frames[0]));
                    host.runOnUiThread(new Runnable() {
                        public void run() {
                            Toast.makeText(host, "Offline speech unavailable. Try Play again.", Toast.LENGTH_SHORT).show();
                        }
                    });
                }
            } finally {
                synchronized (ChatPlayer.this) {
                    if (active()) current = null;
                    if (track != null) track.release();
                }
            }
        }
    }
}
