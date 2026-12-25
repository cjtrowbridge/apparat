/*
 * Supplies private local dialogs and Android document access to the node identity workflow.
 * The Go setup thread waits for one answer while the Activity thread remains responsive.
 */
package com.cjtrowbridge.apparat;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.content.DialogInterface;
import android.net.Uri;
import android.text.InputType;
import android.util.Base64;
import android.view.WindowManager;
import android.widget.EditText;
import com.cjtrowbridge.apparat.apparatmobile.Apparatmobile;
import com.cjtrowbridge.apparat.apparatmobile.KeyDialogs;
import org.json.JSONArray;
import org.json.JSONObject;
import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.util.concurrent.ArrayBlockingQueue;

final class NodeKeys implements KeyDialogs {
    private final Activity activity;
    private final AndroidKeyProtection protection;
    private ArrayBlockingQueue<String> pending;
    private final KeyDocuments documents = new KeyDocuments();
    private boolean closed;
    private boolean started;
    private AlertDialog visible;

    NodeKeys(Activity activity) {
        this.activity = activity;
        this.protection = new AndroidKeyProtection(activity);
    }

    synchronized void start(final StartupDisplay display) {
        if (started || closed) return;
        started = true;
        new Thread(new Runnable() {
            @Override public void run() {
                try {
                    Apparatmobile.setupKeys(NodeKeys.this);
                } finally {
                    activity.runOnUiThread(new Runnable() {
                        @Override public void run() {
                            display.setupFinished();
                        }
                    });
                }
            }
        }, "Apparat-key-setup").start();
    }

    @Override public String ask(String request) {
        final ArrayBlockingQueue<String> answer = new ArrayBlockingQueue<>(1);
        synchronized (this) {
            if (closed || pending != null) return "null";
            pending = answer;
        }
        activity.runOnUiThread(new Runnable() {
            @Override public void run() {
                synchronized (NodeKeys.this) {
                    if (closed || pending != answer) return;
                }
                try {
                    show(new JSONObject(request), answer);
                }
                catch (Exception ignored) {
                    answer.offer("null");
                }
            }
        });
        try {
            return answer.take();
        }
        catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            return "null";
        }
        finally {
            synchronized (this) {
                documents.cancel(answer);
                if (pending == answer) pending = null;
            }
        }
    }

    void close() {
        synchronized (this) {
            closed = true;
            documents.cancel(pending);
            if (pending != null) pending.offer("null");
        }
        if (visible != null) visible.dismiss();
        protection.cancel();
    }

    private static DialogInterface.OnClickListener respond(ArrayBlockingQueue<String> queue,String value) {
        return new DialogInterface.OnClickListener(){
            @Override public void onClick(DialogInterface dialog,int which) {
                queue.offer(value);
            }
        };
    }

    private void show(JSONObject r, ArrayBlockingQueue<String> answer) throws Exception {
        final String op = r.getString("Op");
        String title = r.getString("Title");
        String message = r.getString("Message");
        if (op.equals("available") || op.equals("store") || op.equals("load") || op.equals("remove")) {
            protection.handle(op,r.getString("Value"),answer);
            return;
        }
        if (op.equals("file") || op.equals("save")) {
            boolean save = op.equals("save");
            Intent intent = new Intent(save ? Intent.ACTION_CREATE_DOCUMENT : Intent.ACTION_OPEN_DOCUMENT);
            intent.addCategory(Intent.CATEGORY_OPENABLE);
            intent.setType(save ? "application/json" : "*/*");
            byte[] export = null;
            if (save) {
                export = Base64.decode(r.getString("Value"), Base64.DEFAULT);
                intent.putExtra(Intent.EXTRA_TITLE,"apparat-recovery.json");
            }
            synchronized (this) {
                if (closed || pending != answer) return;
                activity.startActivityForResult(intent, documents.begin(answer, export));
            }
            return;
        }
        AlertDialog.Builder builder = new AlertDialog.Builder(activity).setTitle(title).setMessage(message)
            .setNegativeButton("Cancel",respond(answer,"null"))
            .setOnCancelListener(new DialogInterface.OnCancelListener(){
                @Override public void onCancel(DialogInterface dialog){
                    answer.offer("null");
                }
            });
        if (op.equals("password") || op.equals("text")) {
            EditText input = new EditText(activity);
            input.setSingleLine(true);
            input.setInputType(InputType.TYPE_CLASS_TEXT | (op.equals("password") ? InputType.TYPE_TEXT_VARIATION_PASSWORD : 0) |
                InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS);
            if (android.os.Build.VERSION.SDK_INT >= 26) input.setImportantForAutofill(android.view.View.IMPORTANT_FOR_AUTOFILL_NO);
            builder.setOnDismissListener(new DialogInterface.OnDismissListener() {
                @Override public void onDismiss(DialogInterface dialog) {
                    input.getText().clear();
                }
            });
            builder.setView(input).setPositiveButton("Continue",new DialogInterface.OnClickListener(){
                @Override public void onClick(DialogInterface dialog,int which){
                    String response = JSONObject.quote(input.getText().toString());
                    input.getText().clear();
                    answer.offer(response);
                }
            });
        } else if (op.equals("choose") && r.getJSONArray("Options").length()>2) {
            JSONArray choices=r.getJSONArray("Options");
            String[] labels=new String[choices.length()];
            for (int i=0;i<labels.length;i++) labels[i]=choices.getString(i);
            builder.setMessage(null);
            builder.setItems(labels, new DialogInterface.OnClickListener() {
                public void onClick(DialogInterface dialog,int which) {
                    answer.offer(JSONObject.quote(labels[which]));
                }
            });
        } else if (op.equals("choose") || op.equals("trust")) {
            JSONArray items = r.getJSONArray("Options");
            String first = items.getString(0);
            builder.setPositiveButton(first,respond(answer,JSONObject.quote(first)));
            if (items.length()>1) {
                String other=items.getString(1);
                builder.setNeutralButton(other,respond(answer,JSONObject.quote(other)));
            }
        }
        visible = builder.create();
        if (op.equals("password")) visible.getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
        visible.show();
        if (op.equals("trust")) visible.getWindow().setLayout(-1,-1);
    }

    void documentResult(int code, Uri uri) {
        final ArrayBlockingQueue<String> answer;
        final byte[] output;
        synchronized (this) {
            if (closed) return;
            answer = pending;
            KeyDocuments.Result result = documents.take(code, answer);
            if (result == null) return;
            output = result.output;
        }
        new Thread(new Runnable(){
            @Override public void run(){
                try {
                    if (uri == null) {
                        answer.offer("null");
                        return;
                    }
                    synchronized (NodeKeys.this) {
                        if (closed || pending != answer) return;
                    }
                    if (output != null) {
                        try (OutputStream out=activity.getContentResolver().openOutputStream(uri,"wt")) {
                            out.write(output);
                        }
                        answer.offer(JSONObject.quote(""));
                    } else {
                        try (InputStream in=activity.getContentResolver().openInputStream(uri)) {
                            ByteArrayOutputStream data=new ByteArrayOutputStream();
                            byte[] part=new byte[2048];
                            int n;
                            n=in.read(part);
                            while (n!=-1) {
                                if (data.size()+n>16384) throw new java.io.IOException();
                                data.write(part,0,n);
                                n=in.read(part);
                            }
                            answer.offer(JSONObject.quote(Base64.encodeToString(data.toByteArray(),Base64.NO_WRAP)));
                        }
                    }
                }
                catch (Exception ignored) {
                    answer.offer("null");
                }
                finally {
                    if (output != null) java.util.Arrays.fill(output, (byte) 0);
                }
            }
        },"Apparat-key-document").start();
    }
}
