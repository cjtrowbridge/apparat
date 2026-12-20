/*
 * Splits English chat prose before each independent Pocket TTS generation.
 * Preserve short sentences, list lines and closing quotes. Bound long clauses.
 */
package com.cjtrowbridge.apparat;

import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

final class SpeechPhrases {
    static final int LIMIT = 112;
    private static final Pattern END = Pattern.compile("[.!?…]+[\"'”’)]*(?=\\s|$)");
    private static final Pattern ABBREVIATION = Pattern.compile(
        "(?i)(?:^|\\s)(?:mr|mrs|ms|dr|prof|sr|jr|st|vs|e\\.g|i\\.e|(?:[a-z]\\.)+[a-z]|[a-z])\\.$");
    private static final Pattern TERMINAL = Pattern.compile("[.!?…][\"'”’)]*$");

    static List<String> split(String message) {
        List<String> result = new ArrayList<>();
        for (String line : message.split("[\\r\\n\\u2028\\u2029]+")) {
            String text = line.replaceAll("\\s+", " ").trim();
            Matcher end = END.matcher(text);
            int start = 0;
            while (end.find()) {
                if (end.end() < text.length() && text.charAt(end.start()) == '.') {
                    String prefix = text.substring(Math.max(start, end.end() - 12), end.end());
                    if (ABBREVIATION.matcher(prefix).find()) continue;
                    if (start == 0 && end.end() <= 5 && prefix.matches("[0-9]+\\.")) continue;
                }
                append(result, text.substring(start, end.end()).trim());
                start = end.end();
            }
            append(result, text.substring(start).trim());
        }
        return result;
    }

    private static void append(List<String> result, String text) {
        int start = 0;
        while (text.length() - start > LIMIT) {
            int end = start + LIMIT;
            int space = -1;
            for (int i = end; i > start; i--) {
                if (text.charAt(i) != ' ') continue;
                if (space < 0) space = i;
                if (i - start < LIMIT / 2) break;
                if (",;:—".indexOf(text.charAt(i - 1)) >= 0) {
                    space = i;
                    break;
                }
            }
            if (space > start) end = space;
            else if (Character.isHighSurrogate(text.charAt(end - 1))) end--;
            String chunk = text.substring(start, end);
            if (!TERMINAL.matcher(chunk).find() && ",;:—".indexOf(chunk.charAt(chunk.length()-1)) < 0) {
                chunk += ",";
            }
            result.add(chunk);
            start = end;
            if (text.charAt(start) == ' ') start++;
        }
        if (start == text.length()) return;
        String last = text.substring(start);
        result.add(TERMINAL.matcher(last).find() ? last : last + ".");
    }
}
