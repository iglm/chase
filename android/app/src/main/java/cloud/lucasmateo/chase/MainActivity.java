package cloud.lucasmateo.chase;

import android.Manifest;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.ContentValues;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.provider.MediaStore;
import android.text.InputType;
import android.util.Base64;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.JavascriptInterface;
import android.webkit.JsPromptResult;
import android.webkit.JsResult;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.AdapterView;
import android.widget.ArrayAdapter;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.Spinner;
import android.widget.TextView;
import android.widget.Toast;

import org.json.JSONObject;

import java.io.File;
import java.io.FileOutputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * Chase on Android shows the exact same desktop interface as the
 * Windows install. The embedded Go binary serves internal/desktop
 * only on 127.0.0.1 with a random token; this activity is just the
 * phone shell around that one interface, plus the native phone
 * capabilities the desktop page cannot provide by itself (Keystore
 * settings, microphone, speech, photo OCR and the foreground
 * Telegram/cron service). There is no second phone frontend.
 */
public final class MainActivity extends Activity {
    private final ExecutorService io = Executors.newSingleThreadExecutor();
    private ChaseEngine engine;
    private NativeVoice voice;
    private WebView web;
    private LinearLayout overlay;
    private ScrollView overlayScroll;
    private TextView overlayStatus;
    private Button retryButton;
    private ChaseEngine.DesktopSession desktop;
    private Uri desktopUri;
    private int desktopGeneration = 0;
    private boolean destroyed = false;
    private boolean pageReady = false;
    private boolean serviceOn = false;
    private String lastAnswer = "";
    private boolean voiceModeDisclosed = false;
    private Uri pendingShareUri;
    private final List<String> pendingMessages = new ArrayList<>();
    private ValueCallback<Uri[]> fileCallback;
    private static final int REQ_MIC = 2;
    private static final int REQ_IMAGE = 3;
    private static final int REQ_FILE = 4;
    private static final int REQ_TERMUX = 7;
    private boolean reintentoImportAlVolver = false;
    private volatile boolean importEnCurso = false;

    // Provider dropdown, mirrored from internal/model/providers.go.
    // OpenRouter is first/recommended; official cloud APIs and
    // local runtimes follow. Local gateways must be running on
    // the owner's machine/server; on Android 127.0.0.1 is the phone.
    private static final String[] PROVIDER_IDS = {
            "openrouter", "7api", "9router", "omnirouter", "google",
            "openai", "groq", "together", "huggingface", "deepseek", "mistral", "xai",
            "omniroute", "litellm", "ollama-cloud", "ollama", "lmstudio",
            "freellm", "freelm", "llamacpp", "localai", "vllm", "jan", "gpt4all", "custom"
    };
    private static final String[] PROVIDER_LABELS = {
            "OpenRouter (recomendado)", "7API", "9Router (local)",
            "OmniRouter.app", "Google Gemini (tier gratis oficial)",
            "OpenAI", "Groq", "Together AI", "Hugging Face", "DeepSeek", "Mistral AI", "xAI",
            "OmniRoute (local)", "LiteLLM Proxy (local)", "Ollama Cloud",
            "Ollama (local)", "LM Studio (local)", "FreeLLM (local)", "freelm (local)",
            "llama.cpp (local)", "LocalAI (local)", "vLLM (local)", "Jan (local)",
            "GPT4All (local)", "Otro compatible con OpenAI"
    };
    private static final String[] PROVIDER_BASES = {
            "https://openrouter.ai/api/v1", "https://7api.st/v1",
            "http://127.0.0.1:20128/v1", "https://omnirouter.app/api/v1",
            "https://generativelanguage.googleapis.com/v1beta/openai",
            "https://api.openai.com/v1", "https://api.groq.com/openai/v1",
            "https://api.together.ai/v1", "https://router.huggingface.co/v1", "https://api.deepseek.com",
            "https://api.mistral.ai/v1", "https://api.x.ai/v1",
            "http://127.0.0.1:20128/v1", "http://127.0.0.1:4000/v1",
            "https://ollama.com/v1", "http://127.0.0.1:11434/v1",
            "http://127.0.0.1:1234/v1", "http://127.0.0.1:3001/v1",
            "http://127.0.0.1:4000/v1", "http://127.0.0.1:8080/v1",
            "http://127.0.0.1:8080/v1", "http://127.0.0.1:8000/v1",
            "http://127.0.0.1:1337/v1", "http://127.0.0.1:4891/v1", ""
    };
    private static final String[] PROVIDER_MODELS = {
            "openrouter/auto", "glm-5.3-flash", "kr/claude-sonnet-4.5",
            "Flux/claude-opus-5.5", "gemini-3.1-flash-lite", "gpt-4o-mini",
            "openai/gpt-oss-20b", "openai/gpt-oss-20b", "Qwen/Qwen2.5-7B-Instruct:cheapest", "deepseek-flash",
            "mistral-small-latest", "grok-3-mini", "auto", "auto",
            "gpt-oss:20b", "llama3.1", "local-model", "auto", "auto",
            "local-model", "local-model", "local-model", "local-model", "local-model", ""
    };


    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        engine = new ChaseEngine(this);
        voice = new NativeVoice(this);
        if (Build.VERSION.SDK_INT >= 33) {
            requestPermissions(new String[]{"android.permission.POST_NOTIFICATIONS"}, 1);
        }

        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(Color.parseColor("#0E1411"));

        web = new WebView(this);
        web.setBackgroundColor(Color.parseColor("#0E1411"));
        configureWebView();
        root.addView(web, new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

        overlay = new LinearLayout(this);
        overlay.setOrientation(LinearLayout.VERTICAL);
        overlay.setGravity(Gravity.CENTER);
        overlay.setPadding(dp(28), dp(28), dp(28), dp(28));
        overlay.setBackgroundColor(Color.parseColor("#0E1411"));
        TextView title = new TextView(this);
        title.setText("Chase Desktop");
        title.setTextSize(28);
        title.setTextColor(Color.parseColor("#EEF3EE"));
        title.setGravity(Gravity.CENTER);
        overlay.addView(title);
        overlayStatus = new TextView(this);
        overlayStatus.setText("Abriendo la misma interfaz de Chase que en Windows, servida solo dentro de este teléfono…");
        overlayStatus.setTextSize(16);
        overlayStatus.setTextColor(Color.parseColor("#9FB3A4"));
        overlayStatus.setGravity(Gravity.CENTER);
        overlayStatus.setPadding(0, dp(14), 0, dp(18));
        overlay.addView(overlayStatus);
        retryButton = new Button(this);
        retryButton.setText("Reintentar");
        retryButton.setAllCaps(false);
        retryButton.setVisibility(View.GONE);
        retryButton.setOnClickListener(v -> restartDesktop());
        overlay.addView(retryButton);
        Button importButton = new Button(this);
        importButton.setText("Importar configuración de Termux");
        importButton.setAllCaps(false);
        importButton.setOnClickListener(v -> importarYReiniciar(true));
        overlay.addView(importButton);
        Button configButton = new Button(this);
        configButton.setText("Configurar Chase");
        configButton.setAllCaps(false);
        configButton.setOnClickListener(v -> showSettings());
        overlay.addView(configButton);
        overlayScroll = new ScrollView(this);
        overlayScroll.setFillViewport(true);
        overlayScroll.addView(overlay, new ScrollView.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        root.addView(overlayScroll, new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

        setContentView(root);
        handleShareIntent(getIntent());
        // Agarrar Termux sola: si está instalado, falta el permiso
        // de comandos y la APK no tiene configuración propia, se
        // pide el permiso al abrir; al concederlo importa y abre.
        try {
            TermuxBridge bridge = TermuxBridge.get(this);
            if (ImportTermuxLogic.pedirPermisoAlAbrir(bridge.termuxInstalled(),
                    bridge.permissionGranted(), engine.tieneConfigPropia())) {
                requestPermissions(new String[]{TermuxBridge.PERMISSION}, REQ_TERMUX);
            }
        } catch (Exception ignored) {}
        // Con permiso ya concedido y sin config propia, restartDesktop
        // importa de Termux en cada apertura antes de arrancar el
        // binario; sin permiso importa el callback al concederlo.
        restartDesktop();
    }

    private void configureWebView() {
        WebSettings settings = web.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setAllowFileAccess(false);
        settings.setAllowContentAccess(false);
        settings.setAllowFileAccessFromFileURLs(false);
        settings.setAllowUniversalAccessFromFileURLs(false);
        settings.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        settings.setSafeBrowsingEnabled(true);
        settings.setSupportZoom(false);
        settings.setBuiltInZoomControls(false);
        settings.setDisplayZoomControls(false);
        settings.setTextZoom(100);
        settings.setUseWideViewPort(true);
        settings.setLoadWithOverviewMode(false);
        settings.setMediaPlaybackRequiresUserGesture(false);
        web.addJavascriptInterface(new AndroidBridge(), "ChaseAndroid");
        web.setDownloadListener((url, userAgent, contentDisposition, mimeType, contentLength) -> {
            if (url != null && (url.startsWith("https://") || url.startsWith("http://"))
                    && !isDesktopUrl(Uri.parse(url))) {
                openExternal(Uri.parse(url));
            } else {
                Toast.makeText(this,
                        "Usa Exportar o Descargar dentro de Chase para guardar el archivo.",
                        Toast.LENGTH_LONG).show();
            }
        });
        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                Uri uri = request.getUrl();
                if (isDesktopUrl(uri)) return false;
                if (request.isForMainFrame()) openExternal(uri);
                return true;
            }

            @Override
            public void onPageFinished(WebView view, String url) {
                if (!isDesktopUrl(Uri.parse(url))) return;
                pageReady = true;
                overlayScroll.setVisibility(View.GONE);
                for (String msg : new ArrayList<>(pendingMessages)) sendToDesktop(msg);
                pendingMessages.clear();
                if (pendingShareUri != null) {
                    Uri uri = pendingShareUri;
                    pendingShareUri = null;
                    runOcr(uri);
                }
            }

            @Override
            public void onReceivedError(WebView view, WebResourceRequest request,
                                        WebResourceError error) {
                if (request.isForMainFrame()) {
                    pageReady = false;
                    showOverlay("No pude cargar la interfaz local de Chase: "
                            + error.getDescription() + ". Toca Reintentar.", true);
                }
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback,
                                             FileChooserParams params) {
                if (fileCallback != null) fileCallback.onReceiveValue(null);
                fileCallback = callback;
                Intent intent = params.createIntent();
                intent.addCategory(Intent.CATEGORY_OPENABLE);
                try {
                    startActivityForResult(intent, REQ_FILE);
                    return true;
                } catch (Exception e) {
                    fileCallback = null;
                    Toast.makeText(MainActivity.this,
                            "No pude abrir el selector de archivos.", Toast.LENGTH_LONG).show();
                    return false;
                }
            }

            @Override
            public boolean onJsAlert(WebView view, String url, String message, JsResult result) {
                new AlertDialog.Builder(MainActivity.this)
                        .setMessage(message)
                        .setPositiveButton("Aceptar", (d, w) -> result.confirm())
                        .setOnCancelListener(d -> result.cancel())
                        .show();
                return true;
            }

            @Override
            public boolean onJsConfirm(WebView view, String url, String message, JsResult result) {
                new AlertDialog.Builder(MainActivity.this)
                        .setMessage(message)
                        .setPositiveButton("Sí", (d, w) -> result.confirm())
                        .setNegativeButton("No", (d, w) -> result.cancel())
                        .setOnCancelListener(d -> result.cancel())
                        .show();
                return true;
            }

            @Override
            public boolean onJsPrompt(WebView view, String url, String message,
                                      String defaultValue, JsPromptResult result) {
                EditText input = new EditText(MainActivity.this);
                input.setText(defaultValue == null ? "" : defaultValue);
                input.setSingleLine(true);
                new AlertDialog.Builder(MainActivity.this)
                        .setMessage(message)
                        .setView(input)
                        .setPositiveButton("Aceptar",
                                (d, w) -> result.confirm(input.getText().toString()))
                        .setNegativeButton("Cancelar", (d, w) -> result.cancel())
                        .setOnCancelListener(d -> result.cancel())
                        .show();
                return true;
            }
        });
    }

    private boolean isDesktopUrl(Uri uri) {
        return uri != null && desktopUri != null
                && "http".equals(uri.getScheme())
                && "127.0.0.1".equals(uri.getHost())
                && uri.getPort() == desktopUri.getPort();
    }

    private void openExternal(Uri uri) {
        if (uri == null) return;
        String scheme = uri.getScheme();
        if (!"https".equals(scheme) && !"http".equals(scheme)
                && !"mailto".equals(scheme) && !"tel".equals(scheme)) {
            Toast.makeText(this, "Ese enlace no se puede abrir desde Chase.",
                    Toast.LENGTH_LONG).show();
            return;
        }
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, uri));
        } catch (Exception e) {
            Toast.makeText(this, "No hay una app para abrir ese enlace.",
                    Toast.LENGTH_LONG).show();
        }
    }

    private void showOverlay(String message, boolean canRetry) {
        overlayStatus.setText(message);
        retryButton.setVisibility(canRetry ? View.VISIBLE : View.GONE);
        overlayScroll.setVisibility(View.VISIBLE);
    }

    /** Starts or restarts the embedded desktop server off the UI thread. */
    private void restartDesktop() {
        final int generation = ++desktopGeneration;
        pageReady = false;
        showOverlay("Abriendo la misma interfaz de Chase que en Windows, servida solo dentro de este teléfono…", false);
        io.execute(() -> {
            try {
                ChaseEngine.DesktopSession old = desktop;
                desktop = null;
                desktopUri = null;
                if (old != null) old.stop();
                // Config compartida: si configuró en Termux y la APK
                // no tiene clave usable, se importa sola en cada
                // apertura (permiso ya concedido) antes de abrir, y
                // el resultado se declara: silencio = degradado mudo.
                try {
                    TermuxBridge bridge = TermuxBridge.get(this);
                    if (ImportTermuxLogic.importarAlAbrir(bridge.termuxInstalled(),
                            bridge.permissionGranted(), engine.tieneConfigPropia())) {
                        ChaseEngine.ImportResult r =
                                engine.importarConfigTermuxDetalle(false);
                        runOnUiThread(() -> Toast.makeText(this, r.mensaje,
                                Toast.LENGTH_LONG).show());
                    }
                } catch (Exception ignored) {}
                ChaseEngine.DesktopSession session = engine.startDesktop();
                runOnUiThread(() -> {
                    if (destroyed || generation != desktopGeneration) {
                        session.stop();
                        return;
                    }
                    desktop = session;
                    desktopUri = Uri.parse(session.url);
                    web.loadUrl(session.url);
                    watchDesktop(session, generation);
                });
            } catch (Exception e) {
                runOnUiThread(() -> {
                    if (!destroyed && generation == desktopGeneration) {
                        showOverlay("No pude abrir Chase en este teléfono: "
                                + e.getMessage() + ". Toca Reintentar.", true);
                    }
                });
            }
        });
    }

    /** Importa de Termux declarando el resultado y reinicia el
     *  binario embebido si entró configuración: sin reinicio el
     *  proceso degradado de antes seguiría sin modelo. */
    private void importarYReiniciar(boolean forzar) {
        if (importEnCurso) return;
        importEnCurso = true;
        new Thread(() -> {
            ChaseEngine.ImportResult r = engine.importarConfigTermuxDetalle(forzar);
            importEnCurso = false;
            runOnUiThread(() -> {
                if (destroyed) return;
                Toast.makeText(this, r.mensaje, Toast.LENGTH_LONG).show();
                if (r.ok) restartDesktop();
            });
        }, "chase-import-termux").start();
    }

    @Override
    protected void onResume() {
        super.onResume();
        // Permiso concedido fuera (Ajustes del sistema) y vuelta a la
        // app: reintentar la importación una vez si sigue sin config.
        try {
            TermuxBridge bridge = TermuxBridge.get(this);
            if (!bridge.permissionGranted()) reintentoImportAlVolver = false;
            if (desktop != null && ImportTermuxLogic.importarAlVolver(
                    bridge.termuxInstalled(), bridge.permissionGranted(),
                    engine.tieneConfigPropia(), reintentoImportAlVolver)) {
                reintentoImportAlVolver = true;
                importarYReiniciar(false);
            }
        } catch (Exception ignored) {}
    }

    private void watchDesktop(ChaseEngine.DesktopSession session, int generation) {
        Thread watcher = new Thread(() -> {
            try {
                int code = session.process.waitFor();
                runOnUiThread(() -> {
                    if (!destroyed && generation == desktopGeneration && desktop == session) {
                        pageReady = false;
                        showOverlay("La interfaz local de Chase se detuvo (código " + code
                                + "). Toca Reintentar para abrirla otra vez.", true);
                    }
                });
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
            }
        }, "chase-desktop-watch");
        watcher.setDaemon(true);
        watcher.start();
    }

    private void jsCall(String function, String... args) {
        if (web == null || !pageReady) return;
        StringBuilder js = new StringBuilder("window.").append(function).append('(');
        for (int i = 0; i < args.length; i++) {
            if (i > 0) js.append(',');
            js.append(JSONObject.quote(args[i] == null ? "" : args[i]));
        }
        js.append(')');
        web.evaluateJavascript(js.toString(), null);
    }

    private void sendToDesktop(String msg) {
        if (!pageReady) {
            pendingMessages.add(msg);
            return;
        }
        jsCall("chaseAndroidSend", msg);
    }

    private void setComposer(String text) {
        jsCall("chaseAndroidSetComposer", text);
    }

    private void append(String who, String text) {
        if (pageReady) {
            jsCall("chaseAndroidAdd", who + ": " + text);
        } else {
            Toast.makeText(this, text, Toast.LENGTH_LONG).show();
        }
    }

    private void send(String msg) {
        sendToDesktop(msg);
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        handleShareIntent(intent);
    }

    /** Photo shared from gallery/camera: OCR it locally. */
    private void handleShareIntent(Intent intent) {
        if (intent == null) return;
        if (Intent.ACTION_SEND.equals(intent.getAction())
                && intent.getType() != null && intent.getType().startsWith("image/")) {
            Uri uri = Build.VERSION.SDK_INT >= 33
                    ? intent.getParcelableExtra(Intent.EXTRA_STREAM, Uri.class)
                    : intent.getParcelableExtra(Intent.EXTRA_STREAM);
            if (uri == null) return;
            if (pageReady) runOcr(uri);
            else pendingShareUri = uri;
        }
    }

    /** Native graph dialog, kept as a phone capability beside the desktop graph. */
    private void showGraph() {
        append("Chase", "🕸 Cargando grafo local (0 tokens)…");
        io.execute(() -> {
            try {
                String json = engine.graphJson();
                runOnUiThread(() -> {
                    GraphView gv = new GraphView(this);
                    TextView info = new TextView(this);
                    info.setPadding(dp(14), dp(10), dp(14), dp(10));
                    LinearLayout box = new LinearLayout(this);
                    box.setOrientation(LinearLayout.VERTICAL);
                    box.addView(gv, new LinearLayout.LayoutParams(
                            LinearLayout.LayoutParams.MATCH_PARENT, dp(520)));
                    box.addView(info);
                    gv.setListener(info::setText);
                    try {
                        gv.load(json);
                        info.setText(gv.stats() + "\nToca un nodo para ver vecinos; pellizca para zoom.");
                    } catch (Exception e) {
                        info.setText("No pude leer el grafo: " + e.getMessage());
                    }
                    new AlertDialog.Builder(this)
                            .setTitle("🕸 Grafo de interconexiones")
                            .setView(box)
                            .setPositiveButton("Cerrar", null)
                            .show();
                });
            } catch (Exception e) {
                runOnUiThread(() -> append("Chase", "🕸 No pude cargar el grafo: " + e.getMessage()));
            }
        });
    }

    private String localeTag() {
        String tag = java.util.Locale.getDefault().toLanguageTag();
        return tag == null || tag.isEmpty() ? "es-CO" : tag;
    }

    private void startVoice() {
        if (Build.VERSION.SDK_INT >= 23
                && checkSelfPermission(Manifest.permission.RECORD_AUDIO)
                        != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[]{Manifest.permission.RECORD_AUDIO}, REQ_MIC);
            return;
        }
        listenNow();
    }

    private void listenNow() {
        if (!voiceModeDisclosed) {
            voiceModeDisclosed = true;
            append("Chase", "🎙 Escuchando con " + voice.modeLabel()
                    + ". Lo que digas entra igual que si lo escribieras: lo frecuente cuesta 0 tokens.");
        } else {
            append("Chase", "🎙 Escuchando…");
        }
        voice.startListening(localeTag(), new NativeVoice.Listener() {
            @Override public void onPartial(String text) {
                runOnUiThread(() -> setComposer(text));
            }
            @Override public void onFinal(String text) {
                runOnUiThread(() -> {
                    setComposer("");
                    send(text);
                });
            }
            @Override public void onError(String plainMessage) {
                runOnUiThread(() -> append("Chase", "🎙 " + plainMessage));
            }
        });
    }

    private void toggleSpeech() {
        speakText(lastAnswer);
    }

    private void speakText(String text) {
        if (voice.isSpeaking()) {
            voice.stopSpeaking();
            return;
        }
        if (text == null || text.trim().isEmpty()) {
            Toast.makeText(this, "Todavía no hay respuesta para leer", Toast.LENGTH_SHORT).show();
            return;
        }
        lastAnswer = text;
        if (!voice.speak(text, localeTag())) {
            Toast.makeText(this, "Este teléfono no tiene motor de voz instalado", Toast.LENGTH_LONG).show();
        }
    }

    private void pickImage() {
        Intent pick = new Intent(Intent.ACTION_OPEN_DOCUMENT);
        pick.addCategory(Intent.CATEGORY_OPENABLE);
        pick.setType("image/*");
        try {
            startActivityForResult(pick, REQ_IMAGE);
        } catch (Exception e) {
            append("Chase", "📷 No pude abrir el selector de fotos en este teléfono.");
        }
    }

    private void runOcr(Uri uri) {
        append("Chase", "📷 Leyendo la foto con " + NativeOcr.engineLabel() + "…");
        io.execute(() -> NativeOcr.recognize(this, uri, new NativeOcr.Callback() {
            @Override public void onText(OcrText.Cleaned cleaned, int confidence) {
                runOnUiThread(() -> showOcrPreview(cleaned, confidence));
            }
            @Override public void onError(String plainMessage) {
                runOnUiThread(() -> append("Chase", "📷 " + plainMessage));
            }
        }));
    }

    /** OCR text is confirmed by the owner before anything acts on it. */
    private void showOcrPreview(OcrText.Cleaned cleaned, int confidence) {
        EditText preview = new EditText(this);
        preview.setText(cleaned.text);
        preview.setMinLines(4);
        preview.setMaxLines(12);
        String title = cleaned.truncated
                ? "Texto leído (recortado a " + OcrText.MAX_OCR_CHARS + " caracteres)"
                : "Texto leído de la foto";
        if (confidence >= 0) title += " · confianza " + confidence + "%";
        new AlertDialog.Builder(this)
                .setTitle(title)
                .setMessage("Revísalo y corrígelo si hace falta. Guardarlo como nota cuesta 0 tokens; "
                        + "preguntar usa el modelo solo si tú lo pides.")
                .setView(preview)
                .setPositiveButton("Guardar nota (0 tokens)", (d, w) -> {
                    String cmd = OcrText.noteCommand(preview.getText().toString());
                    if (cmd.isEmpty()) {
                        Toast.makeText(this, "No hay texto para guardar", Toast.LENGTH_SHORT).show();
                    } else {
                        send(cmd);
                    }
                })
                .setNeutralButton("Preguntar…", (d, w) -> {
                    String prefill = OcrText.questionPrefill(preview.getText().toString());
                    if (prefill.isEmpty()) {
                        Toast.makeText(this, "No hay texto para preguntar", Toast.LENGTH_SHORT).show();
                    } else {
                        setComposer(prefill);
                    }
                })
                .setNegativeButton("Copiar", (d, w) -> copyText(preview.getText().toString()))
                .show();
    }

    private void copyText(String text) {
        ClipboardManager cm = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm != null) {
            cm.setPrimaryClip(ClipData.newPlainText("Chase", text == null ? "" : text));
            Toast.makeText(this, "Copiado", Toast.LENGTH_SHORT).show();
        }
    }

    private boolean toggleService() {
        Intent svc = new Intent(this, ChaseService.class);
        if (serviceOn) {
            stopService(svc);
            serviceOn = false;
            Toast.makeText(this, "Chase detenido en segundo plano", Toast.LENGTH_SHORT).show();
        } else {
            if (Build.VERSION.SDK_INT >= 26) startForegroundService(svc);
            else startService(svc);
            serviceOn = true;
            Toast.makeText(this, "Chase en marcha: Telegram + cron", Toast.LENGTH_SHORT).show();
        }
        return serviceOn;
    }

    private String safeFileName(String name) {
        String clean = name == null ? "chase.txt" : name.replaceAll("[\\\\/:*?\"<>|]", "_").trim();
        return clean.isEmpty() ? "chase.txt" : clean;
    }

    private void saveDownload(String name, byte[] data, String mimeType) {
        String fileName = safeFileName(name);
        io.execute(() -> {
            try {
                String where;
                if (Build.VERSION.SDK_INT >= 29) {
                    ContentValues values = new ContentValues();
                    values.put(MediaStore.Downloads.DISPLAY_NAME, fileName);
                    values.put(MediaStore.Downloads.MIME_TYPE,
                            mimeType == null || mimeType.isEmpty() ? "application/octet-stream" : mimeType);
                    values.put(MediaStore.Downloads.RELATIVE_PATH, Environment.DIRECTORY_DOWNLOADS);
                    values.put(MediaStore.Downloads.IS_PENDING, 1);
                    Uri uri = getContentResolver().insert(
                            MediaStore.Downloads.EXTERNAL_CONTENT_URI, values);
                    if (uri == null) throw new IllegalStateException("Android no creó el archivo");
                    try (OutputStream out = getContentResolver().openOutputStream(uri)) {
                        if (out == null) throw new IllegalStateException("Android no abrió el archivo");
                        out.write(data);
                    }
                    values.clear();
                    values.put(MediaStore.Downloads.IS_PENDING, 0);
                    getContentResolver().update(uri, values, null, null);
                    where = "Descargas/" + fileName;
                } else {
                    File dir = getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS);
                    if (dir == null) dir = getFilesDir();
                    //noinspection ResultOfMethodCallIgnored
                    dir.mkdirs();
                    File file = new File(dir, fileName);
                    try (FileOutputStream out = new FileOutputStream(file)) {
                        out.write(data);
                    }
                    where = file.getAbsolutePath();
                }
                String saved = where;
                runOnUiThread(() -> Toast.makeText(this,
                        "Guardado en " + saved, Toast.LENGTH_LONG).show());
            } catch (Exception e) {
                runOnUiThread(() -> Toast.makeText(this,
                        "No pude guardar el archivo: " + e.getMessage(), Toast.LENGTH_LONG).show());
            }
        });
    }

    /** Bridge used only by the loopback desktop page inside this app. */
    public final class AndroidBridge {
        @JavascriptInterface public void openSettings() {
            runOnUiThread(MainActivity.this::showSettings);
        }

        @JavascriptInterface public boolean toggleService() {
            boolean next = !serviceOn;
            runOnUiThread(MainActivity.this::toggleService);
            return next;
        }

        @JavascriptInterface public boolean serviceOn() {
            return serviceOn;
        }

        @JavascriptInterface public void startVoice() {
            runOnUiThread(MainActivity.this::startVoice);
        }

        @JavascriptInterface public void speak(String text) {
            runOnUiThread(() -> speakText(text));
        }

        @JavascriptInterface public void speakLast() {
            runOnUiThread(MainActivity.this::toggleSpeech);
        }

        @JavascriptInterface public void pickPhoto() {
            runOnUiThread(MainActivity.this::pickImage);
        }

        @JavascriptInterface public void showGraph() {
            runOnUiThread(MainActivity.this::showGraph);
        }

        @JavascriptInterface public void showTermux() {
            runOnUiThread(MainActivity.this::showTermuxPanel);
        }

        @JavascriptInterface public void checkForUpdates() {
            runOnUiThread(() -> ApkUpdater.check(MainActivity.this, io));
        }

        @JavascriptInterface public void copyText(String text) {
            runOnUiThread(() -> MainActivity.this.copyText(text));
        }

        private static final int MAX_SAVE_TEXT_CHARS = 8 * 1024 * 1024;
        private static final int MAX_SAVE_BASE64_CHARS = 24 * 1024 * 1024; // ~18 MiB decoded

        private boolean originAllowed() {
            final boolean[] ok = {false};
            final java.util.concurrent.CountDownLatch latch = new java.util.concurrent.CountDownLatch(1);
            runOnUiThread(() -> {
                try {
                    String url = web != null ? web.getUrl() : null;
                    ok[0] = url != null && isDesktopUrl(Uri.parse(url));
                } finally {
                    latch.countDown();
                }
            });
            try {
                latch.await(1500, java.util.concurrent.TimeUnit.MILLISECONDS);
            } catch (InterruptedException ignored) {
                Thread.currentThread().interrupt();
            }
            return ok[0];
        }

        private String sanitizeDownloadName(String name) {
            if (name == null || name.isEmpty()) return "chase-export";
            String clean = name.replace('\\', '/');
            int slash = clean.lastIndexOf('/');
            if (slash >= 0) clean = clean.substring(slash + 1);
            clean = clean.replace("..", "_").replaceAll("[\\x00-\\x1F\\x7F]", "_").trim();
            if (clean.isEmpty() || ".".equals(clean)) return "chase-export";
            return clean.length() > 120 ? clean.substring(0, 120) : clean;
        }

        @JavascriptInterface public void setLastAnswer(String text) {
            if (!originAllowed()) return;
            lastAnswer = text == null ? "" : text;
        }

        @JavascriptInterface public void saveTextFile(String name, String content) {
            if (!originAllowed()) return;
            String body = content == null ? "" : content;
            if (body.length() > MAX_SAVE_TEXT_CHARS) {
                runOnUiThread(() -> Toast.makeText(MainActivity.this,
                        "Archivo demasiado grande para guardar desde la app.", Toast.LENGTH_LONG).show());
                return;
            }
            saveDownload(sanitizeDownloadName(name), body.getBytes(StandardCharsets.UTF_8),
                    "text/plain");
        }

        @JavascriptInterface public void saveBase64File(String name, String base64, String mimeType) {
            if (!originAllowed()) return;
            try {
                String b64 = base64 == null ? "" : base64;
                if (b64.length() > MAX_SAVE_BASE64_CHARS) {
                    runOnUiThread(() -> Toast.makeText(MainActivity.this,
                            "Archivo demasiado grande para decodificar en el teléfono.", Toast.LENGTH_LONG).show());
                    return;
                }
                saveDownload(sanitizeDownloadName(name), Base64.decode(b64, Base64.DEFAULT), mimeType);
            } catch (Exception e) {
                runOnUiThread(() -> Toast.makeText(MainActivity.this,
                        "No pude guardar el archivo: " + e.getMessage(), Toast.LENGTH_LONG).show());
            }
        }
    }

    @Override
    public void onRequestPermissionsResult(int requestCode, String[] permissions, int[] results) {
        super.onRequestPermissionsResult(requestCode, permissions, results);
        if (requestCode == REQ_TERMUX) {
            // Caso Lucas 0.42: conceder RUN_COMMAND (al abrir o desde
            // el panel) no disparaba nada y el chat quedaba degradado
            // con el doctor en verde. Ahora importa y reinicia.
            boolean concedido = results.length > 0
                    && results[0] == PackageManager.PERMISSION_GRANTED;
            if (ImportTermuxLogic.importarTrasConceder(concedido,
                    engine.tieneConfigPropia())) {
                reintentoImportAlVolver = true;
                importarYReiniciar(false);
            } else if (!concedido) {
                Toast.makeText(this, "Sin el permiso de comandos de Termux la APK "
                        + "no puede importar tu configuración de Termux; puedes "
                        + "configurar Chase adentro o concederlo en el panel Termux.",
                        Toast.LENGTH_LONG).show();
            }
        } else if (requestCode == REQ_MIC) {
            if (results.length > 0 && results[0] == PackageManager.PERMISSION_GRANTED) {
                listenNow();
            } else {
                append("Chase", "🎙 Sin permiso de micrófono no puedo escucharte. Escríbemelo y lo hago igual, a 0 tokens en lo frecuente.");
            }
        }
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == REQ_IMAGE && resultCode == RESULT_OK && data != null && data.getData() != null) {
            runOcr(data.getData());
        } else if (requestCode == REQ_FILE && fileCallback != null) {
            Uri[] result = null;
            if (resultCode == RESULT_OK && data != null) {
                if (data.getClipData() != null) {
                    result = new Uri[data.getClipData().getItemCount()];
                    for (int i = 0; i < result.length; i++) {
                        result[i] = data.getClipData().getItemAt(i).getUri();
                    }
                } else if (data.getData() != null) {
                    result = new Uri[]{data.getData()};
                }
            }
            fileCallback.onReceiveValue(result);
            fileCallback = null;
        }
    }

    @Override
    public void onBackPressed() {
        if (web != null && web.canGoBack()) web.goBack();
        else super.onBackPressed();
    }

    private int dp(int v) {
        return (int) (v * getResources().getDisplayMetrics().density);
    }

    private EditText field(String hint, String value, boolean secret) {
        EditText e = new EditText(this);
        e.setHint(hint);
        e.setText(value);
        e.setSingleLine(true);
        if (secret) {
            e.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        }
        return e;
    }

    /** Secret field that never preloads the decrypted value:
     *  empty means "keep the stored one", and an undecryptable
     *  secret is declared instead of looking empty-and-erasable. */
    private EditText secretField(String label, String name) {
        EditText e = field(label, "", true);
        if (engine.secretUnreadable(name)) {
            e.setHint(label + " · ⚠️ guardada pero no se pudo descifrar: escribe una nueva");
        } else if (engine.hasSecret(name)) {
            e.setHint(label + " · •••• configurada, vacío = conservar");
        } else {
            e.setHint(label + " · sin configurar");
        }
        return e;
    }

    private void showSettings() {
        LinearLayout form = new LinearLayout(this);
        form.setOrientation(LinearLayout.VERTICAL);
        int pad = dp(18);
        form.setPadding(pad, pad, pad, 0);
        // Provider dropdown: OpenRouter recommended first, then
        // official cloud APIs, local gateways and custom. Choosing fills
        // base/model defaults; both stay editable below.
        TextView providerLabel = new TextView(this);
        providerLabel.setText("Proveedor de API (lista desplegable)");
        Spinner provider = new Spinner(this);
        ArrayAdapter<String> providerAdapter = new ArrayAdapter<>(
                this, android.R.layout.simple_spinner_item, PROVIDER_LABELS);
        providerAdapter.setDropDownViewResource(android.R.layout.simple_spinner_dropdown_item);
        provider.setAdapter(providerAdapter);
        String savedProvider = engine.plainOr("provider", "openrouter");
        int savedIndex = 0;
        for (int i = 0; i < PROVIDER_IDS.length; i++) {
            if (PROVIDER_IDS[i].equals(savedProvider)) savedIndex = i;
        }
        provider.setSelection(savedIndex);
        EditText apiBase = field("URL base API (OpenRouter por defecto)",
                engine.plainOr("api_base", "https://openrouter.ai/api/v1"), false);
        EditText modelCheap = field("Modelo diario",
                engine.plainOr("model_cheap", "openrouter/auto"), false);
        EditText modelStrong = field("Modelo fuerte (opcional)",
                engine.getPlain("model_strong"), false);
        EditText apiKey = secretField("Clave API (OpenRouter u otra oficial/local compatible)", "api_key");
        EditText fallbackModels = field("Modelos de respaldo misma API, separados por coma (opcional)",
                engine.getPlain("fallback_models"), false);
        EditText fallbackChain = secretField("Otras APIs de respaldo: https://api.ejemplo.com/v1|modelo|clave ; … (opcional)", "fallback_chain");
        fallbackChain.setSingleLine(false);
        fallbackChain.setMinLines(2);
        EditText geminiKey = secretField("Clave API de Google, tier gratis oficial (opcional, respaldo)", "gemini_key");
        EditText geminiModel = field("Modelo Google de respaldo", engine.plainOr("gemini_model", "gemini-3.1-flash-lite"), false);
        EditText tgToken = secretField("Token bot Telegram (BotFather, bot propio)", "telegram_token");
        EditText owner = field("Tu ID numérico de Telegram (dueño)", engine.getPlain("owner_id"), false);
        EditText searxng = field("SearXNG propio (opcional, https://…)", engine.getPlain("searxng_url"), false);
        EditText brave = secretField("Clave Brave Search (opcional)", "brave_key");
        EditText gembridge = field("GemBridge MCP URL (opcional, https://…/mcp)", engine.getPlain("gembridge_url"), false);
        EditText connectorsJson = secretField("Conectores/MCP JSON (opcional, lista mcp-http)", "connectors_json");
        connectorsJson.setSingleLine(false);
        connectorsJson.setMinLines(2);
        Button importTermux = new Button(this);
        importTermux.setText("Importar configuración de Termux");
        importTermux.setAllCaps(false);
        importTermux.setOnClickListener(v -> importarYReiniciar(true));
        form.addView(importTermux);
        form.addView(providerLabel);
        form.addView(provider);
        form.addView(apiBase);
        form.addView(modelCheap);
        form.addView(modelStrong);
        form.addView(apiKey);
        form.addView(fallbackModels);
        form.addView(fallbackChain);
        form.addView(geminiKey);
        form.addView(geminiModel);
        form.addView(tgToken);
        form.addView(owner);
        form.addView(searxng);
        form.addView(brave);
        form.addView(gembridge);
        form.addView(connectorsJson);

        boolean[] firstSelection = {true};
        provider.setOnItemSelectedListener(new AdapterView.OnItemSelectedListener() {
            @Override public void onItemSelected(AdapterView<?> parent, View view, int pos, long id) {
                if (firstSelection[0]) { firstSelection[0] = false; return; }
                if (!PROVIDER_BASES[pos].isEmpty()) apiBase.setText(PROVIDER_BASES[pos]);
                if (!PROVIDER_MODELS[pos].isEmpty()) modelCheap.setText(PROVIDER_MODELS[pos]);
            }
            @Override public void onNothingSelected(AdapterView<?> parent) {}
        });
        TextView note = new TextView(this);
        note.setText("OpenRouter es el recomendado. OpenRouter, OmniRouter.app y las APIs oficiales (Google, OpenAI, Groq, Together, DeepSeek, Mistral, xAI) funcionan en la nube con tu clave; 9Router, OmniRoute, LiteLLM, Ollama y LM Studio son locales y deben estar corriendo en tu equipo o servidor (en Android, 127.0.0.1 es el teléfono). La API de Google es solo una opción compatible de respaldo. URL base y modelo quedan editables. Si la principal falla, Chase prueba solo los respaldos en orden. Las claves se guardan cifradas con el Keystore de Android. Sin clave respondo determinista y desde la memoria, 0 tokens.");
        form.addView(note);
        ScrollView sv = new ScrollView(this);
        sv.addView(form);
        new AlertDialog.Builder(this)
                .setTitle("Configurar Chase")
                .setView(sv)
                .setPositiveButton("Guardar", (d, w) -> {
                    try {
                        engine.putPlain("provider", PROVIDER_IDS[provider.getSelectedItemPosition()]);
                        engine.putPlain("api_base", apiBase.getText().toString());
                        engine.putPlain("model_cheap", modelCheap.getText().toString());
                        engine.putPlain("model_strong", modelStrong.getText().toString());
                        engine.putPlain("fallback_models", fallbackModels.getText().toString());
                        engine.putSecretIfPresent("fallback_chain", fallbackChain.getText().toString());
                        engine.putSecretIfPresent("api_key", apiKey.getText().toString());
                        engine.putSecretIfPresent("gemini_key", geminiKey.getText().toString());
                        engine.putPlain("gemini_model", geminiModel.getText().toString());
                        engine.putSecretIfPresent("telegram_token", tgToken.getText().toString());
                        engine.putSecretIfPresent("brave_key", brave.getText().toString());
                        engine.putPlain("owner_id", owner.getText().toString());
                        engine.putPlain("searxng_url", searxng.getText().toString());
                        engine.putPlain("gembridge_url", gembridge.getText().toString());
                        engine.putSecretIfPresent("connectors_json", connectorsJson.getText().toString());
                        Toast.makeText(this, "Guardado cifrado 🐶. Reinicio la interfaz local para aplicar.", Toast.LENGTH_SHORT).show();
                        restartDesktop();
                    } catch (Exception e) {
                        Toast.makeText(this, "No pude guardar: " + e.getMessage(), Toast.LENGTH_LONG).show();
                    }
                })
                .setNegativeButton("Cancelar", null)
                .show();
    }


    /** Panel nativo ligero Termux: doctor con semáforos, frenos,
     *  auditoría, modo campo y pánico. Aditivo: no reemplaza la
     *  interfaz desktop ni ninguna capacidad existente. */
    private void showTermuxPanel() {
        TermuxBridge bridge = TermuxBridge.get(this);
        java.util.function.Function<Boolean, String> sem = ok -> ok ? "🟢" : "🔴";
        String texto = "Tablero doctor 🐶\n"
                + sem.apply(bridge.termuxInstalled()) + " Termux instalado\n"
                + sem.apply(bridge.termuxApiInstalled()) + " Termux:API instalada\n"
                + sem.apply(bridge.permissionGranted()) + " Permiso RUN_COMMAND para Chase\n"
                + sem.apply(bridge.firmasCompatibles()) + " Firmas Termux/Termux:API compatibles (misma fuente)\n"
                + (bridge.panico() ? "🔴 Modo pánico ACTIVO: puente apagado\n"
                                   : "🟢 Puente encendido (allow-external-apps=true en Termux)\n")
                + (bridge.modoCampo() ? "🌱 Modo campo activo\n" : "")
                + "PairGuard: token local de sesión por loopback; BridgeDeck: scriptlets Widget y eventos Tasker con timeout y aborto por grupo.\n"
                + "\nFrenos: SMS y llamada nunca salen directos; Chase muestra el texto o número exacto y solo tu confirmación ejecuta. Reintentos no duplican.\n"
                + "Privacidad: el puente solo acepta binarios termux-* declarados, con token de sesión por loopback; la auditoría guarda binario, decisión y duración, nunca textos ni secretos.\n\n"
                + "Auditoría reciente:\n" + bridge.auditTail(6);
        LinearLayout form = new LinearLayout(this);
        form.setOrientation(LinearLayout.VERTICAL);
        form.setPadding(dp(20), dp(12), dp(20), dp(12));
        TextView tv = new TextView(this);
        tv.setText(texto);
        form.addView(tv);
        String[][] acciones = {
                {"Importar configuración de Termux", "importar"},
                {"Pedir permiso RUN_COMMAND", "permiso"},
                {"Abrir Termux", "abrir"},
                {"Termux estado (en el chat)", "estado"},
                {"🌱 Modo campo híbrido (HomePulse)", "hibrido"},
                {"Grafo local (LocalGraph)", "grafo"},
                {"Planificador (ScheduleView)", "planificador"},
                {"Auditoría y permisos (AuditAndPerms)", "permisos"},
                {"Batería del celular", "bateria"},
                {bridge.modoCampo() ? "Apagar modo campo" : "Encender modo campo", "campo"},
                {"Rotar token de emparejamiento", "rotar"},
                {"Compartir auditoría (evidencia)", "auditoria"},
                {bridge.panico() ? "Salir del modo pánico" : "Modo pánico: apagar puente", "panico"},
        };
        AlertDialog[] holder = new AlertDialog[1];
        for (String[] a : acciones) {
            Button b = new Button(this);
            b.setText(a[0]);
            b.setAllCaps(false);
            b.setOnClickListener(v -> {
                switch (a[1]) {
                    case "importar":
                        holder[0].dismiss(); importarYReiniciar(true); break;
                    case "permiso":
                        requestPermissions(new String[]{TermuxBridge.PERMISSION}, REQ_TERMUX);
                        break;
                    case "abrir":
                        Intent launch = getPackageManager().getLaunchIntentForPackage("com.termux");
                        if (launch != null) startActivity(launch);
                        else Toast.makeText(this, "Termux no está instalado (F-Droid)", Toast.LENGTH_LONG).show();
                        break;
                    case "estado":
                        holder[0].dismiss(); send("termux estado"); break;
                    case "hibrido":
                        holder[0].dismiss(); send("modo campo hibrido"); break;
                    case "grafo":
                        holder[0].dismiss(); send("grafo"); break;
                    case "planificador":
                        holder[0].dismiss(); send("estado sincronizacion offline"); break;
                    case "permisos":
                        holder[0].dismiss(); send("accesos termux"); break;
                    case "bateria":
                        holder[0].dismiss(); send("bateria del celular"); break;
                    case "campo":
                        bridge.setModoCampo(!bridge.modoCampo());
                        Toast.makeText(this, bridge.modoCampo()
                                ? "Modo campo encendido 🌱 (aplica al reiniciar la interfaz)"
                                : "Modo campo apagado", Toast.LENGTH_LONG).show();
                        holder[0].dismiss(); showTermuxPanel(); break;
                    case "rotar":
                        bridge.rotarToken();
                        Toast.makeText(this, "Token rotado; reinicio la interfaz para re-emparejar", Toast.LENGTH_LONG).show();
                        holder[0].dismiss(); restartDesktop(); break;
                    case "auditoria": {
                        Intent share = new Intent(Intent.ACTION_SEND);
                        share.setType("text/plain");
                        share.putExtra(Intent.EXTRA_SUBJECT, "Chase: auditoría puente Termux");
                        share.putExtra(Intent.EXTRA_TEXT, bridge.auditTail(100));
                        startActivity(Intent.createChooser(share, "Compartir evidencia"));
                        break;
                    }
                    case "panico":
                        bridge.setPanico(!bridge.panico());
                        Toast.makeText(this, bridge.panico()
                                ? "Modo pánico: puente apagado ya"
                                : "Puente encendido de nuevo", Toast.LENGTH_LONG).show();
                        holder[0].dismiss(); showTermuxPanel(); break;
                }
            });
            form.addView(b);
        }
        ScrollView sv = new ScrollView(this);
        sv.addView(form);
        holder[0] = new AlertDialog.Builder(this)
                .setTitle("📱 Termux en este teléfono")
                .setView(sv)
                .setNegativeButton("Cerrar", null)
                .show();
    }

    @Override
    protected void onDestroy() {
        destroyed = true;
        desktopGeneration++;
        if (desktop != null) {
            ChaseEngine.DesktopSession session = desktop;
            desktop = null;
            new Thread(session::stop, "chase-desktop-stop").start();
        }
        if (voice != null) voice.shutdown();
        if (web != null) {
            web.removeJavascriptInterface("ChaseAndroid");
            web.stopLoading();
            web.destroy();
        }
        io.shutdownNow();
        super.onDestroy();
    }
}
