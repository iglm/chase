package cloud.lucasmateo.chase;

/**
 * Dependency-free checks for the pure voice/OCR text rules.
 * Run: javac -d /tmp/chase-test android/app/src/main/java/cloud/lucasmateo/chase/VoiceText.java \
 *        android/app/src/main/java/cloud/lucasmateo/chase/OcrText.java \
 *        android/app/src/main/java/cloud/lucasmateo/chase/ImportTermuxLogic.java \
 *        android/test/cloud/lucasmateo/chase/PureLogicTest.java
 *      java -cp /tmp/chase-test cloud.lucasmateo.chase.PureLogicTest
 */
public final class PureLogicTest {
    private static int checks = 0;

    private static void eq(Object want, Object got, String what) {
        checks++;
        if (want == null ? got != null : !want.equals(got)) {
            throw new AssertionError(what + ": want <" + want + "> got <" + got + ">");
        }
    }

    private static void ok(boolean cond, String what) {
        checks++;
        if (!cond) throw new AssertionError(what);
    }

    public static void main(String[] args) {
        // Transcript cleaning: whitespace collapse, null, cap.
        eq("recuérdame mañana a las 7", VoiceText.cleanTranscript("  recuérdame\n mañana   a las 7 "), "transcript");
        eq("", VoiceText.cleanTranscript(null), "transcript null");
        eq("", VoiceText.cleanTranscript("   "), "transcript blank");
        StringBuilder longText = new StringBuilder();
        for (int i = 0; i < 3000; i++) longText.append('a');
        ok(VoiceText.cleanTranscript(longText.toString()).length() == VoiceText.MAX_TRANSCRIPT_CHARS,
                "transcript cap");

        // Speech preparation: no markdown, no spelled-out URLs, capped.
        String speech = VoiceText.forSpeech("**Hola** 🐶 mira https://example.invalid/x\n- punto");
        ok(!speech.contains("*") && !speech.contains("http") && speech.contains("enlace en pantalla"),
                "speech cleanup: " + speech);
        StringBuilder longAnswer = new StringBuilder();
        for (int i = 0; i < 200; i++) longAnswer.append("Frase de prueba número ").append(i).append(". ");
        String capped = VoiceText.forSpeech(longAnswer.toString());
        ok(capped.endsWith("El resto está en pantalla."), "speech cap declared");
        ok(VoiceText.wasCappedForSpeech(longAnswer.toString()), "wasCapped");
        ok(!VoiceText.wasCappedForSpeech("corto"), "not capped");

        // OCR cleaning: blank lines, cap declared.
        OcrText.Cleaned c = OcrText.clean("Recibo\r\n\r\n\r\nTotal  50.000\r\n");
        eq("Recibo\n\nTotal 50.000", c.text, "ocr clean");
        ok(!c.truncated, "ocr not truncated");
        StringBuilder big = new StringBuilder();
        for (int i = 0; i < 7000; i++) big.append('x');
        OcrText.Cleaned bigClean = OcrText.clean(big.toString());
        ok(bigClean.truncated && bigClean.text.length() == OcrText.MAX_OCR_CHARS, "ocr cap");

        // Note command: deterministic, single line, capped.
        String note = OcrText.noteCommand("Recibo de café\nTotal 50.000\nGracias");
        eq("anota que Recibo de café · Total 50.000 · Gracias", note, "note command");
        ok(!note.contains("\n"), "note single line");
        ok(OcrText.noteCommand(big.toString()).length() <= OcrText.MAX_NOTE_CHARS + 20,
                "note cap");

        // Question prefill keeps the text for an explicit owner ask.
        ok(OcrText.questionPrefill("Total 50.000").contains("Total 50.000"), "prefill");

        // Empty OCR never becomes an empty note or a question about
        // nothing (owner cleared the preview before tapping).
        eq("", OcrText.noteCommand("  \n\n "), "empty note");
        eq("", OcrText.noteCommand(null), "null note");
        eq("", OcrText.questionPrefill(""), "empty prefill");

        // Control/zero-width noise from OCR engines is dropped,
        // line structure and accents survive.
        eq("Café\nTotal", OcrText.clean("Café\u0007\u200B  \nTotal\uFEFF").text, "ocr noise");

        // Caps never split a surrogate pair (emoji at the boundary).
        StringBuilder emoji = new StringBuilder();
        for (int i = 0; i < VoiceText.MAX_TRANSCRIPT_CHARS - 1; i++) emoji.append('a');
        emoji.append("🐶🐶");
        String cappedTranscript = VoiceText.cleanTranscript(emoji.toString());
        ok(!Character.isHighSurrogate(cappedTranscript.charAt(cappedTranscript.length() - 1)),
                "transcript surrogate");
        StringBuilder ocrEmoji = new StringBuilder();
        for (int i = 0; i < OcrText.MAX_OCR_CHARS - 1; i++) ocrEmoji.append('x');
        ocrEmoji.append("🐶🐶");
        OcrText.Cleaned ocrCap = OcrText.clean(ocrEmoji.toString());
        ok(ocrCap.truncated
                && !Character.isHighSurrogate(ocrCap.text.charAt(ocrCap.text.length() - 1)),
                "ocr surrogate");

        // Markdown links are spoken by label, never by URL.
        String linkSpeech = VoiceText.forSpeech("Mira [la guía](https://example.invalid/g) hoy");
        ok(linkSpeech.contains("la guía") && !linkSpeech.contains("http")
                && !linkSpeech.contains("enlace en pantalla"), "link speech: " + linkSpeech);

        // wasCapped does not false-positive on a short answer that
        // merely ends with the cap sentence.
        ok(!VoiceText.wasCappedForSpeech("Listo. El resto está en pantalla."), "cap false positive");

        // Caso exacto Lucas 0.42 (Reno7): Gemini en Termux, permiso
        // concedido DESPUES desde el panel, doctor verde, chat
        // degradado. Conceder debe importar; abrir con permiso ya
        // concedido y sin config debe importar en cada apertura.
        ok(ImportTermuxLogic.importarTrasConceder(true, false),
                "conceder RUN_COMMAND importa (caso Lucas)");
        ok(!ImportTermuxLogic.importarTrasConceder(false, false),
                "denegar no importa");
        ok(!ImportTermuxLogic.importarTrasConceder(true, true),
                "con config propia no se pisa al conceder");
        ok(ImportTermuxLogic.importarAlAbrir(true, true, false),
                "abrir con permiso y sin config importa sola");
        ok(!ImportTermuxLogic.importarAlAbrir(true, false, false),
                "abrir sin permiso no importa todavia");
        ok(ImportTermuxLogic.pedirPermisoAlAbrir(true, false, false),
                "abrir sin permiso lo pide solo");
        ok(!ImportTermuxLogic.pedirPermisoAlAbrir(false, false, false),
                "sin Termux no se pide permiso");
        ok(ImportTermuxLogic.importarAlVolver(true, true, false, false),
                "volver de Ajustes con permiso reintenta");
        ok(!ImportTermuxLogic.importarAlVolver(true, true, false, true),
                "al volver no se reintenta en bucle");
        eq("google", ImportTermuxLogic.proveedorImportado("", true, false),
                "Gemini sola manda como google");
        eq("openrouter", ImportTermuxLogic.proveedorImportado("openrouter", true, true),
                "proveedor declarado manda");
        ok(ImportTermuxLogic.geminiManda("openrouter", true, false),
                "openrouter guardado sin clave no descarta Gemini");
        ok(!ImportTermuxLogic.geminiManda("openrouter", true, true),
                "con clave openrouter Gemini es respaldo");

        System.out.println("PureLogicTest OK (" + checks + " checks)");
    }
}
