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

    /** Collapse whitespace and cap; empty means nothing was heard. */
    public static String cleanTranscript(String raw) {
        if (raw == null) return "";
        String s = raw.replaceAll("\\s+", " ").trim();
        if (s.length() > MAX_TRANSCRIPT_CHARS) {
            s = s.substring(0, MAX_TRANSCRIPT_CHARS).trim();
        }
        return s;
    }

    /**
     * Prepare an answer for TTS: drop markdown/code fences, links
     * and emoji-ish symbols that engines spell out letter by letter,
     * collapse blank lines, and cap the length honestly (the caller
     * can tell the user the full text is on screen).
     */
    public static String forSpeech(String raw) {
        if (raw == null) return "";
        String s = raw;
        s = s.replaceAll("(?s)```.*?```", " (código en pantalla) ");
        s = s.replaceAll("https?://\\S+", " (enlace en pantalla) ");
        s = s.replaceAll("[#*_`>|]", " ");
        s = s.replaceAll("[\\p{So}\\p{Cs}]", " ");
        s = s.replaceAll("\\s+", " ").trim();
        if (s.length() > MAX_SPEECH_CHARS) {
            int cut = s.lastIndexOf(". ", MAX_SPEECH_CHARS);
            if (cut < MAX_SPEECH_CHARS / 2) cut = MAX_SPEECH_CHARS;
            s = s.substring(0, cut).trim() + ". El resto está en pantalla.";
        }
        return s;
    }

    public static boolean wasCappedForSpeech(String raw) {
        return raw != null && forSpeech(raw).endsWith("El resto está en pantalla.");
    }
}
