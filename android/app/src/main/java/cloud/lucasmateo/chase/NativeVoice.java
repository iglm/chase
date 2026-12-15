package cloud.lucasmateo.chase;

import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.os.Bundle;
import android.speech.RecognitionListener;
import android.speech.RecognizerIntent;
import android.speech.SpeechRecognizer;
import android.speech.tts.TextToSpeech;

import java.util.ArrayList;
import java.util.Locale;

/**
 * Native Android voice, both ways, with zero Chase tokens:
 *
 *  - Speech in: the framework SpeechRecognizer. When the phone
 *    offers on-device recognition (API 31+ and a language pack),
 *    that is used and audio never leaves the phone. Otherwise the
 *    phone's default recognition service is used with
 *    EXTRA_PREFER_OFFLINE — on many phones that service is Google's
 *    and MAY use the internet; modeLabel() says which case applies
 *    so the UI can disclose it before the owner speaks. Either
 *    way it is not Chase's model API and costs no tokens, and no
 *    audio file is stored by Chase.
 *  - Speech out: the framework TextToSpeech engine, fully local.
 *
 * The transcript enters the exact same natural flow as typed text
 * (deterministic router first), so "¿qué hora es?" spoken costs
 * the same 0 tokens as typed. Honest limits: recognition quality
 * and offline language packs depend on the phone/OEM; there is no
 * wake word and no background listening (Android forbids it for
 * this kind of app, and Chase does not pretend otherwise).
 */
public final class NativeVoice {
    public interface Listener {
        void onPartial(String text);
        void onFinal(String text);
        void onError(String plainMessage);
    }

    private final Context ctx;
    private SpeechRecognizer recognizer;
    private TextToSpeech tts;
    private boolean ttsReady = false;
    private String pendingSpeech;

    public NativeVoice(Context ctx) {
        this.ctx = ctx.getApplicationContext();
    }

    public static boolean recognitionAvailable(Context ctx) {
        return SpeechRecognizer.isRecognitionAvailable(ctx);
    }

    public static boolean onDeviceAvailable(Context ctx) {
        return Build.VERSION.SDK_INT >= 31
                && SpeechRecognizer.isOnDeviceRecognitionAvailable(ctx);
    }

    /** Plain-language disclosure of where the audio goes. */
    public String modeLabel() {
        if (onDeviceAvailable(ctx)) {
            return "reconocimiento en el teléfono, sin internet";
        }
        return "servicio de voz del teléfono (puede usar internet; no usa tokens de Chase ni guarda el audio)";
    }

    public void startListening(String localeTag, Listener listener) {
        stopListening();
        if (!recognitionAvailable(ctx)) {
            listener.onError("Este teléfono no tiene servicio de reconocimiento de voz. Escríbemelo y lo hago igual.");
            return;
        }
        recognizer = onDeviceAvailable(ctx)
                ? SpeechRecognizer.createOnDeviceSpeechRecognizer(ctx)
                : SpeechRecognizer.createSpeechRecognizer(ctx);
        recognizer.setRecognitionListener(new RecognitionListener() {
            @Override public void onReadyForSpeech(Bundle p) {}
            @Override public void onBeginningOfSpeech() {}
            @Override public void onRmsChanged(float rms) {}
            @Override public void onBufferReceived(byte[] b) {}
            @Override public void onEndOfSpeech() {}
            @Override public void onPartialResults(Bundle p) {
                String t = firstResult(p);
                if (!t.isEmpty()) listener.onPartial(t);
            }
            @Override public void onResults(Bundle p) {
                String t = VoiceText.cleanTranscript(firstResult(p));
                if (t.isEmpty()) {
                    listener.onError("No te entendí. Habla de nuevo, más cerca y sin ruido, o escríbemelo.");
                } else {
                    listener.onFinal(t);
                }
            }
            @Override public void onError(int code) {
                listener.onError(plainError(code));
            }
            @Override public void onEvent(int type, Bundle p) {}
        });
        Intent intent = new Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH);
        intent.putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL,
                RecognizerIntent.LANGUAGE_MODEL_FREE_FORM);
        intent.putExtra(RecognizerIntent.EXTRA_LANGUAGE, localeTag);
        intent.putExtra(RecognizerIntent.EXTRA_PARTIAL_RESULTS, true);
        intent.putExtra(RecognizerIntent.EXTRA_MAX_RESULTS, 1);
        intent.putExtra(RecognizerIntent.EXTRA_PREFER_OFFLINE, true);
        try {
            recognizer.startListening(intent);
        } catch (Exception e) {
            listener.onError("No pude abrir el micrófono. Revisa el permiso de micrófono o escríbemelo.");
        }
    }

    private static String firstResult(Bundle p) {
        if (p == null) return "";
        ArrayList<String> results =
                p.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION);
        if (results == null || results.isEmpty() || results.get(0) == null) return "";
        return results.get(0);
    }

    private static String plainError(int code) {
        switch (code) {
            case SpeechRecognizer.ERROR_NO_MATCH:
            case SpeechRecognizer.ERROR_SPEECH_TIMEOUT:
                return "No te entendí. Habla de nuevo, más cerca y sin ruido, o escríbemelo.";
            case SpeechRecognizer.ERROR_INSUFFICIENT_PERMISSIONS:
                return "Falta el permiso de micrófono. Actívalo para Chase en Ajustes o escríbemelo.";
            case SpeechRecognizer.ERROR_NETWORK:
            case SpeechRecognizer.ERROR_NETWORK_TIMEOUT:
                return "El servicio de voz del teléfono necesita internet y no lo hay. Escríbemelo y lo hago igual, a 0 tokens.";
            case SpeechRecognizer.ERROR_RECOGNIZER_BUSY:
                return "El micrófono está ocupado un momento. Inténtalo otra vez.";
            case SpeechRecognizer.ERROR_LANGUAGE_UNAVAILABLE:
            case SpeechRecognizer.ERROR_LANGUAGE_NOT_SUPPORTED:
                return "Este teléfono no tiene el idioma de voz instalado para reconocimiento. Escríbemelo y lo hago igual.";
            default:
                return "La voz falló esta vez. Escríbemelo y lo hago igual.";
        }
    }

    public void stopListening() {
        if (recognizer != null) {
            try { recognizer.cancel(); } catch (Exception ignored) {}
            try { recognizer.destroy(); } catch (Exception ignored) {}
            recognizer = null;
        }
    }

    // --- speech out -------------------------------------------------

    /** Speak an answer locally. Returns false if no engine exists. */
    public boolean speak(String text, String localeTag) {
        String clean = VoiceText.forSpeech(text);
        if (clean.isEmpty()) return false;
        if (tts == null) {
            pendingSpeech = clean;
            tts = new TextToSpeech(ctx, status -> {
                ttsReady = status == TextToSpeech.SUCCESS;
                if (ttsReady) {
                    Locale loc = Locale.forLanguageTag(localeTag);
                    int r = tts.setLanguage(loc);
                    if (r == TextToSpeech.LANG_MISSING_DATA
                            || r == TextToSpeech.LANG_NOT_SUPPORTED) {
                        tts.setLanguage(new Locale("es"));
                    }
                    if (pendingSpeech != null) {
                        tts.speak(pendingSpeech, TextToSpeech.QUEUE_FLUSH, null, "chase");
                        pendingSpeech = null;
                    }
                }
            });
            return true;
        }
        if (!ttsReady) {
            pendingSpeech = clean;
            return true;
        }
        tts.speak(clean, TextToSpeech.QUEUE_FLUSH, null, "chase");
        return true;
    }

    public boolean isSpeaking() {
        return tts != null && tts.isSpeaking();
    }

    public void stopSpeaking() {
        pendingSpeech = null;
        if (tts != null) tts.stop();
    }

    public void shutdown() {
        stopListening();
        if (tts != null) {
            tts.stop();
            tts.shutdown();
            tts = null;
            ttsReady = false;
        }
    }
}
