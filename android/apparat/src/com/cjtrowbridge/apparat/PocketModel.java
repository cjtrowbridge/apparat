/*
 * Runs the pinned 18M drifting-head Pocket TTS graphs on one synthesis worker.
 * Each phrase starts from Alba's cached prompt. No audio encoder or network input.
 */
package com.cjtrowbridge.apparat;

import ai.onnxruntime.*;
import android.content.res.AssetManager;
import java.io.*;
import java.nio.*;
import java.util.*;
import org.json.*;

final class PocketModel implements AutoCloseable {
    private final OrtEnvironment env = OrtEnvironment.getEnvironment();
    private final OrtSession[] sessions = new OrtSession[3];
    private final Map<String,Integer> vocab = new HashMap<>();
    private final double[] scores = new double[4000];
    private final Random noise = new Random();
    private final JSONArray decoder;
    private final float[] voice, table;
    private int longest;

    private static byte[] read(AssetManager assets, String name) throws IOException {
        try (InputStream stream = assets.open("pocket/" + name)) {
            byte[] bytes = new byte[stream.available()];
            new DataInputStream(stream).readFully(bytes);
            return bytes;
        }
    }
    private static float[] expand(byte[] data) {
        ShortBuffer buf = ByteBuffer.wrap(data).order(ByteOrder.LITTLE_ENDIAN).asShortBuffer();
        float[] output = new float[buf.remaining()];
        for (int i = 0; i < output.length; i++) {
            output[i] = Float.intBitsToFloat(buf.get() << 16);
        }
        return output;
    }
    PocketModel(AssetManager assets) throws Exception {
        voice = expand(read(assets, "alba.bin"));
        table = expand(read(assets, "text.bin"));
        decoder = new JSONArray(new String(read(assets, "decoder.json"), "UTF-8"));
        JSONArray pieces = new JSONArray(new String(read(assets, "tokens.json"), "UTF-8"));
        int pieceCount = pieces.length();
        for (int i = 260; i < pieceCount; i++) {
            JSONArray row = pieces.getJSONArray(i);
            String piece = row.getString(0);
            vocab.put(piece, i);
            scores[i] = row.getDouble(1);
            longest = Math.max(longest, piece.length());
        }
        try (OrtSession.SessionOptions options = new OrtSession.SessionOptions()) {
            options.setIntraOpNumThreads(2);
            options.setInterOpNumThreads(1);
            options.addConfigEntry("session.intra_op.allow_spinning", "0");
            sessions[0] = env.createSession(read(assets, "flow_lm_main_int8.onnx"), options);
            sessions[1] = env.createSession(read(assets, "flow_lm_flow.onnx"), options);
            sessions[2] = env.createSession(read(assets, "mimi_decoder.onnx"), options);
        } catch (Exception e) {
            close();
            throw e;
        }
    }
    public void close() {
        for (OrtSession session : sessions) {
            if (session != null) {
                try {
                    session.close();
                } catch (OrtException ignored) {
                    // All other sessions still need closing.
                }
            }
        }
    }

    // SentencePiece Unigram Viterbi search, with byte fallback for unseen characters.
    private List<Integer> tokens(String text) throws IOException {
        String input = "▁" + text.replace(' ', '▁');
        int n = input.length();
        double[] best = new double[n+1];
        Arrays.fill(best, Double.NEGATIVE_INFINITY);
        best[0] = 0;
        int[] previous = new int[n+1];
        for (int i = 0; i < n; i++) {
            int first = i + Character.charCount(input.codePointAt(i));
            int last = Math.min(n, i + longest);
            for (int j = first; j <= last; j++) {
                Integer id = vocab.get(input.substring(i, j));
                if (id == null && j != first) continue;
                double value = best[i] + (id == null ? -100 : scores[id]);
                if (value > best[j]) {
                    previous[j] = i;
                    best[j] = value;
                }
            }
        }
        LinkedList<Integer> result = new LinkedList<>();
        for (int j = n; j > 0; j = previous[j]) {
            String part = input.substring(previous[j], j);
            Integer id = vocab.get(part);
            if (id != null) result.addFirst(id);
            else {
                byte[] bytes = part.getBytes("UTF-8");
                for (int i = bytes.length - 1; i >= 0; i--) result.addFirst(4 + (bytes[i] & 255));
            }
        }
        return result;
    }

    private OnnxTensor tensor(float[] data, long... shape) throws OrtException {
        return OnnxTensor.createTensor(env, FloatBuffer.wrap(data), shape);
    }
    private OnnxTensor counter(long value) throws OrtException {
        LongBuffer data = LongBuffer.allocate(1);
        data.put(0, value);
        long[] shape = new long[1];
        shape[0] = 1;
        return OnnxTensor.createTensor(env, data, shape);
    }

    // Keep native state outputs alive until the following step has consumed them.
    private final class State implements AutoCloseable {
        final Map<String,OnnxTensor> initial = new HashMap<>();
        OrtSession.Result result;
        void step(OrtSession session, Map<String,OnnxTensor> inputs) throws OrtException {
            for (String key : initial.keySet()) {
                inputs.put(key, result == null ? initial.get(key) :
                    (OnnxTensor) result.get("out_" + key).get());
            }
            OrtSession.Result next = session.run(inputs);
            if (result != null) result.close();
            else OnnxValue.close(initial.values());
            result = next;
        }
        OnnxTensor output(String key) {
            return (OnnxTensor) result.get(key).get();
        }
        public void close() {
            if (result != null) result.close();
            else OnnxValue.close(initial.values());
        }
    }
    private void init(State lm, State audio, int capacity) throws Exception {
        lm.initial.put("state_offset", counter(127));
        for (int i = 0; i < 8; i++) {
            float[] cache = new float[2 * capacity * 512];
            for (int k = 0; k < 2; k++) {
                System.arraycopy(voice, (2*i+k)*127*512, cache, k*capacity*512, 127*512);
            }
            lm.initial.put("state_cache_" + i, tensor(cache, 2, 1, capacity, 8, 64));
        }
        int total = decoder.length();
        for (int i = 0; i < total; i++) {
            JSONObject state = decoder.getJSONObject(i);
            JSONArray dims = state.getJSONArray("shape");
            long[] shape = new long[dims.length()];
            int count = 1;
            for (int j = 0; j < shape.length; j++) {
                shape[j] = dims.getInt(j);
                count *= shape[j];
            }
            audio.initial.put(state.getString("name"), i == 0 ? counter(0) : tensor(new float[count], shape));
        }
    }
    private float[] sample(OnnxTensor condition) throws Exception {
        float[] x = new float[32];
        for (int i = 0; i < x.length; i++) x[i] = (float)(noise.nextGaussian() * Math.sqrt(0.3));
        try (OnnxTensor random = tensor(x, 1, 32)) {
            Map<String,OnnxTensor> args = new HashMap<>();
            args.put("x", random);
            args.put("c", condition);
            try (OrtSession.Result result = sessions[1].run(args)) {
                ((OnnxTensor) result.get(0)).getFloatBuffer().get(x);
                return x;
            }
        }
    }
    interface Sink {
        boolean active();
        void write(float[] pcm) throws Exception;
    }
    void speak(String text, Sink sink) throws Exception {
        boolean first = true;
        for (String part : SpeechPhrases.split(text)) {
            if (!sink.active()) return;
            if (!first) sink.write(new float[2400]);
            phrase(part, sink);
            first = false;
        }
    }
    private void phrase(String text, Sink sink) throws Exception {
        if (!sink.active()) return;
        List<Integer> ids = tokens(text);
        int count = ids.size();
        int frames = 25 + (count * 25 + 5) / 6;
        if (count > 90) {
            int middle = text.offsetByCodePoints(0, text.codePointCount(0, text.length()) / 2);
            int split = text.lastIndexOf(' ', middle);
            if (split < 1) split = middle;
            phrase(text.substring(0, split).trim(), sink);
            if (sink.active()) sink.write(new float[2400]);
            phrase(text.substring(split).trim(), sink);
            return;
        }
        float[] embeddings = new float[count * 512];
        int offset = 0;
        for (int id : ids) {
            System.arraycopy(table, id * 512, embeddings, offset, 512);
            offset += 512;
        }
        try (State lm = new State();
             State audio = new State();
             OnnxTensor empty = tensor(new float[0], 1, 0, 512)) {
            init(lm, audio, 127 + count + frames);
            try (OnnxTensor seq = tensor(new float[0], 1, 0, 32);
                 OnnxTensor words = tensor(embeddings, 1, count, 512)) {
                Map<String,OnnxTensor> prompt = new HashMap<>();
                prompt.put("sequence", seq);
                prompt.put("text_embeddings", words);
                lm.step(sessions[0], prompt);
            }
            float[] latent = new float[32];
            Arrays.fill(latent, Float.NaN);
            int end = frames;
            for (int i = 0; i < end; i++) {
                if (!sink.active()) return;
                try (OnnxTensor seq = tensor(latent, 1, 1, 32)) {
                    Map<String,OnnxTensor> args = new HashMap<>();
                    args.put("sequence", seq);
                    args.put("text_embeddings", empty);
                    lm.step(sessions[0], args);
                }
                if (i >= 6 && lm.output("eos_logit").getFloatBuffer().get() > -1) {
                    end = Math.min(end, i + (text.split(" ").length <= 4 ? 5 : 3));
                }
                latent = sample(lm.output("conditioning"));
                try (OnnxTensor frame = tensor(latent, 1, 1, 32)) {
                    Map<String,OnnxTensor> args = new HashMap<>();
                    args.put("latent", frame);
                    audio.step(sessions[2], args);
                }
                float[] pcm = new float[1920];
                audio.output("audio").getFloatBuffer().get(pcm);
                sink.write(pcm);
            }
        }
    }
}
