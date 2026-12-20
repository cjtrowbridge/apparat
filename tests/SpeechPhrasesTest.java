/*
 * Verifies the offline reader separates sentences without losing words.
 * Run with the production SpeechPhrases class on the host JDK.
 */
package com.cjtrowbridge.apparat;

import java.util.Arrays;
import java.util.List;

public final class SpeechPhrasesTest {
    private static void expect(String input, String... expected) {
        List<String> actual = SpeechPhrases.split(input);
        if (!actual.equals(Arrays.asList(expected))) throw new AssertionError(actual);
    }
    public static void main(String[] args) {
        expect("One. Two? Three! next.", "One.", "Two?", "Three!", "next.");
        expect("It leaves at 8. Bring water.", "It leaves at 8.", "Bring water.");
        expect("Heading\n\n1. First item\r\n2. Next item", "Heading.", "1. First item.", "2. Next item.");
        expect("Dr. Li paid 3.25. “Really?” Yes!", "Dr. Li paid 3.25.", "“Really?”", "Yes!");
        expect("  \t\n ");
        String prefix = "The train leaves the main station early tomorrow morning,";
        String suffix = "so come to the meeting point at least ten minutes before departure.";
        expect(prefix + " " + suffix, prefix, suffix);
        String longWord = "a".repeat(111) + "😀" + "b".repeat(80);
        expect(longWord, "a".repeat(111) + ",", "😀" + "b".repeat(80) + ".");
    }
}
