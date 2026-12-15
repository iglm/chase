package cloud.lucasmateo.chase;

/**
 * Pure text rules for native voice (no Android imports, so they are
 * unit-testable on any JVM): how a transcript is cleaned before it
 * enters the same natural flow as typed text, and how an answer is
 * prepared for text-to-speech. Voice must never inflate tokens:
 * the transcript goes to the deterministic router first, exactly
 * like typing, and speech output is local and free.
 */
public final class VoiceText {
    /** Longest answer read aloud in one go; the rest stays on screen. */
    public static final int MAX_SPEECH_CHARS = 1500;
    /** Longest transcript accepted as one turn (a dictation, not a file). */
    public static final int MAX_TRANSCRIPT_CHARS = 2000;

    private VoiceText() {}

    /**
     * Cap by UTF-16 length without splitting a surrogate pair: a cut
     * landing between the halves of an emoji would leave a broken
     * character the router/TTS then chokes on, so it backs off one.
     */
    static String cap(String s, int max) {
        if (s.length() <= max) return s;
        int cut = max;
        if (cut > 0 && Character.isHighSurrogate(s.charAt(cut - 1))) cut--;
        return s.substring(0, cut).trim();
    }

    /** Collapse whitespace, drop control chars, and cap. */
    public static String cleanTranscript(String raw) {
        if (raw == null) return "";
        String s = raw.replaceAll("[\\p{Cc}\\p{Cf}]", " ")
                .replaceAll("\\s+", " ").trim();
        return cap(s, MAX_TRANSCRIPT_CHARS);
    }

    /** Speech cleanup before the length cap (shared with wasCapped). */
    private static String cleanForSpeech(String raw) {
        String s = raw;
        s = s.replaceAll("(?s)```.*?```", " (código en pantalla) ");
        // Markdown link: speak the label, never the URL.
        s = s.replaceAll("\\[([^\\]]+)\\]\\([^)]*\\)", "$1");
        s = s.replaceAll("https?://\\S+", " (enlace en pantalla) ");
        s = s.replaceAll("[#*_`>|]", " ");
        s = s.replaceAll("[\\p{So}\\p{Cs}\\p{Cc}\\p{Cf}]", " ");
        return s.replaceAll("\\s+", " ").trim();
    }

    /**
     * Prepare an answer for TTS: drop markdown/code fences, links
     * and emoji-ish symbols that engines spell out letter by letter,
     * collapse blank lines, and cap the length honestly (the caller
     * can tell the user the full text is on screen).
     */
    public static String forSpeech(String raw) {
        if (raw == null) return "";
        String s = cleanForSpeech(raw);
        if (s.length() > MAX_SPEECH_CHARS) {
            int cut = s.lastIndexOf(". ", MAX_SPEECH_CHARS);
            if (cut < MAX_SPEECH_CHARS / 2) {
                s = cap(s, MAX_SPEECH_CHARS);
            } else {
                s = s.substring(0, cut).trim();
            }
            s += ". El resto está en pantalla.";
        }
        return s;
    }

    /**
     * True only when forSpeech actually cut text. (Checking the
     * output suffix alone false-positived on answers that happened
     * to end with that sentence.)
     */
    public static boolean wasCappedForSpeech(String raw) {
        return raw != null && cleanForSpeech(raw).length() > MAX_SPEECH_CHARS;
    }
}
