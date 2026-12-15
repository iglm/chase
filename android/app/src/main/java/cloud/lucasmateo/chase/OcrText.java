package cloud.lucasmateo.chase;

/**
 * Pure text rules for native OCR (no Android imports, unit-testable
 * on any JVM). The token rule is the design: OCR runs on the phone
 * and its text is shown to the owner for confirmation BEFORE
 * anything acts on it. The default actions are free — save as a
 * note (deterministic, 0 tokens) or copy — and asking the model
 * about the text is an explicit owner choice, never automatic.
 * The photo itself is never sent to a model by default.
 */
public final class OcrText {
    /** Cap for extracted text kept/shown: a page, not a book. */
    public static final int MAX_OCR_CHARS = 6000;
    /** Cap for the flattened note form. */
    public static final int MAX_NOTE_CHARS = 1500;

    private OcrText() {}

    public static final class Cleaned {
        public final String text;
        public final boolean truncated;
        Cleaned(String text, boolean truncated) {
            this.text = text;
            this.truncated = truncated;
        }
    }

    /** Cap without splitting a surrogate pair (emoji/astral chars). */
    static String cap(String s, int max) {
        if (s.length() <= max) return s;
        int cut = max;
        if (cut > 0 && Character.isHighSurrogate(s.charAt(cut - 1))) cut--;
        return s.substring(0, cut).trim();
    }

    /**
     * Normalize line endings/blank lines and cap, declaring the cut.
     * Control and zero-width characters (OCR/engine noise) are
     * dropped, keeping only the line structure; trailing spaces go.
     */
    public static Cleaned clean(String raw) {
        if (raw == null) return new Cleaned("", false);
        String s = raw.replace("\r\n", "\n").replace('\r', '\n');
        s = s.replaceAll("[\\p{Cc}&&[^\\n\\t]]", "");
        s = s.replaceAll("[\\u200B-\\u200F\\uFEFF]", "");
        s = s.replaceAll("[ \\t]+", " ");
        s = s.replaceAll(" +\\n", "\n");
        s = s.replaceAll("\\n{3,}", "\n\n").trim();
        if (s.length() > MAX_OCR_CHARS) {
            return new Cleaned(cap(s, MAX_OCR_CHARS), true);
        }
        return new Cleaned(s, false);
    }

    /**
     * Flatten OCR text into the deterministic note command the Go
     * core already understands ("anota que …", 0 tokens). Lines are
     * joined with " · " so structure survives in one line.
     */
    public static String noteCommand(String ocrText) {
        Cleaned c = clean(ocrText);
        if (c.text.isEmpty()) return ""; // never save an empty note
        String flat = c.text.replaceAll("\\s*\\n\\s*", " · ").trim();
        if (flat.length() > MAX_NOTE_CHARS) {
            flat = cap(flat, MAX_NOTE_CHARS) + "…";
        }
        return "anota que " + flat;
    }

    /**
     * Prefill for an explicit owner question about the OCR text.
     * Empty OCR text yields "" so the caller can say so instead of
     * prefilling a question about nothing.
     */
    public static String questionPrefill(String ocrText) {
        Cleaned c = clean(ocrText);
        if (c.text.isEmpty()) return "";
        return "Sobre este texto que leí de una foto, explícame lo importante:\n" + c.text;
    }
}
