/*
 * Exercise update rejection without invoking the installer or reading keys.
 * Synthetic signer labels represent equality of Android Signature values.
 */
package com.cjtrowbridge.apparat;

public final class UpdateEligibilityTest {
    private static Object[] keys(Object... values) {
        return values;
    }

    private static final Object[] ONE = keys("one");

    private static void check(String name, Object[] oldKeys, Object[] newKeys,
                              long oldCode, long newCode, String expected) {
        String result = UpdateEligibility.rejection("app", name, oldKeys, newKeys, oldCode, newCode);
        if (!java.util.Objects.equals(result, expected)) throw new AssertionError(expected);
    }

    public static void main(String[] args) {
        check("other", ONE, ONE, 1, 2, "unable_package");
        check(null, ONE, ONE, 1, 2, "unable_package");
        Object[][] invalid = new Object[5][];
        invalid[1] = new Object[0];
        invalid[2] = new Object[1];
        invalid[3] = keys("other");
        invalid[4] = keys("one", "two");
        for (Object[] keys : invalid) {
            check("app", ONE, keys, 2, 1, "unable_signer");
            check("app", keys, ONE, 1, 2, "unable_signer");
        }
        check("app", new Object[0], new Object[0], 1, 2, "unable_signer");
        check("app", new Object[1], new Object[1], 1, 2, "unable_signer");
        check("app", ONE, ONE, 221, 220, "no_newer_update");
        check("app", ONE, ONE, 221, 221, "no_newer_update");
        check("app", ONE, keys("one"), 221, 222, null);
        check("app", ONE, ONE, 1L << 32, 1L << 33, null);
    }
}
