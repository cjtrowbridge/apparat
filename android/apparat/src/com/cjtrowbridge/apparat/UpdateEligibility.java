/*
 * Check downloaded Android metadata before asking for install permission and
 * before handing the APK to Android. Published packages have one signer.
 */
package com.cjtrowbridge.apparat;

final class UpdateEligibility {
    private UpdateEligibility() {}

    static String rejection(String installed, String candidate, Object[] trusted,
                            Object[] incoming, long oldCode, long newCode) {
        if (installed == null || installed.isEmpty() || !installed.equals(candidate)) {
            return "unable_package";
        }
        if (trusted == null || incoming == null || trusted.length != 1 || incoming.length != 1
                || trusted[0] == null || !trusted[0].equals(incoming[0])) {
            return "unable_signer";
        }
        if (newCode <= oldCode) return "no_newer_update";
        return null;
    }
}
