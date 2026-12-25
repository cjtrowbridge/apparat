/*
 * Exercise one-shot Android identity picker results with disposable bytes.
 * No Android account, file provider or real backup is involved.
 */
package com.cjtrowbridge.apparat;

public final class KeyDocumentsTest {
    private static void require(boolean ok) {
        if (!ok) throw new AssertionError("Recovery picker routed to the wrong request");
    }

    public static void main(String[] args) {
        KeyDocuments first = new KeyDocuments();
        Object a = new Object();
        Object b = new Object();
        byte[] data = new byte[2];
        data[0] = 12;
        data[1] = 31;
        int save = first.begin(a, data);
        require(first.take(save, b) == null);
        require(first.take(7261, a) == null && first.take(7262, a) == null);
        first.cancel(b);
        require(first.take(save, a).output == data);
        require(first.take(save, a) == null);
        int open = first.begin(b, null);
        require(first.take(save, b) == null);
        require(first.take(open, b).output == null);
        require(first.take(open, b) == null);

        int abandoned = first.begin(a, data);
        int savedState = KeyDocuments.checkpoint();
        first.cancel(a);
        require(data[0] == 0 && data[1] == 0);
        require(first.take(abandoned, a) == null);

        KeyDocuments.restore(savedState + 10);
        KeyDocuments.restore(savedState);
        KeyDocuments replacement = new KeyDocuments();
        byte[] second = new byte[1];
        second[0] = 27;
        int fresh = replacement.begin(b, second);
        require(fresh == savedState + 10);
        require(replacement.take(abandoned, b) == null);
        require(replacement.take(open, b) == null);
        require(replacement.take(fresh, b).output[0] == 27);
        require(replacement.take(fresh, b) == null);

        KeyDocuments.restore(0xffff);
        int last = replacement.begin(a, null);
        require(last == 0xffff);
        replacement.cancel(a);
        try {
            replacement.begin(b, null);
            throw new AssertionError("Exhausted request numbers wrapped");
        } catch (IllegalStateException expected) {
            require(replacement.take(last, b) == null);
        }
    }
}
