package cloud.lucasmateo.chase;

import android.Manifest;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.graphics.Color;
import android.os.Build;
import android.os.Bundle;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.AdapterView;
import android.widget.ArrayAdapter;
import android.widget.ScrollView;
import android.widget.Spinner;
import android.widget.TextView;
import android.widget.Toast;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * Chase on Android, native: chat with the real Go agent embedded
 * in the APK. No commands to learn — "busca quién es…",
 * "recuérdame mañana a las 7…" and pasted links just work, exactly
 * like Telegram. Settings hold the API key / Telegram bot,
 * encrypted with the Android Keystore.
 */
public final class MainActivity extends Activity {
    private final ExecutorService io = Executors.newSingleThreadExecutor();
    private ChaseEngine engine;
    private TextView chat;
    private ScrollView scroll;
    private EditText input;
    private boolean serviceOn = false;
    private NativeVoice voice;
    private String lastAnswer = "";
    private boolean voiceModeDisclosed = false;
    private static final int REQ_MIC = 2;
    private static final int REQ_IMAGE = 3;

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

        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setBackgroundColor(Color.parseColor("#FFF8E1"));
        int pad = dp(14);
        root.setPadding(pad, pad, pad, pad);

        TextView title = new TextView(this);
        title.setText("Chase 🐶");
        title.setTextSize(26);
        title.setTextColor(Color.parseColor("#4E342E"));
        root.addView(title);

        TextView sub = new TextView(this);
        sub.setText("Agente liviano en tu teléfono, sin comandos que aprender y cuidando tokens.");
        sub.setTextColor(Color.parseColor("#6D4C41"));
        root.addView(sub);

        LinearLayout buttons = new LinearLayout(this);
        buttons.setOrientation(LinearLayout.HORIZONTAL);
        buttons.addView(button("Configurar", v -> showSettings()));
        buttons.addView(button("Estado", v -> send("/status")));
        buttons.addView(button("Telegram/cron", v -> toggleService()));
        root.addView(buttons);

        // Native voice/OCR + savings: all local, 0 Chase tokens.
        // Hablar = framework speech recognition (on-device when
        // the phone offers it); Escuchar = local TTS; Leer foto =
        // on-device OCR when the engine is bundled (declared
        // honestly when it is not); Ahorro = the real 14-day
        // measurement from the ledger.
        LinearLayout buttons2 = new LinearLayout(this);
        buttons2.setOrientation(LinearLayout.HORIZONTAL);
        buttons2.addView(button("🎙 Hablar", v -> startVoice()));
        buttons2.addView(button("🔊 Escuchar", v -> toggleSpeech()));
        buttons2.addView(button("📷 Leer foto", v -> pickImage()));
        buttons2.addView(button("Ahorro 14 días", v -> send("/ahorro14")));
        buttons2.addView(button("Conectores/MCP", v -> send("conectores")));
        buttons2.addView(button("🕸 Grafo", v -> showGraph()));
        root.addView(buttons2);

        scroll = new ScrollView(this);
        chat = new TextView(this);
        chat.setTextSize(16);
        chat.setTextColor(Color.parseColor("#3E2723"));
        chat.setPadding(0, dp(10), 0, dp(10));
        scroll.addView(chat);
        root.addView(scroll, new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, 0, 1f));

        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.setGravity(Gravity.CENTER_VERTICAL);
        input = new EditText(this);
        input.setHint("Escríbele natural: busca quién es…, recuérdame mañana…");
        input.setMinLines(1);
        input.setMaxLines(4);
        row.addView(input, new LinearLayout.LayoutParams(0,
                LinearLayout.LayoutParams.WRAP_CONTENT, 1f));
        row.addView(button("Enviar", v -> {
            String msg = input.getText().toString().trim();
            if (!msg.isEmpty()) {
                input.setText("");
                send(msg);
            }
        }));
        root.addView(row);
        setContentView(root);

        append("Chase", "¡Hola! Soy Chase 🐶, corriendo nativo en este teléfono. " +
                "Pídeme natural: «busca quién es…», pégame un enlace, " +
                "«recuérdame mañana a las 7…» o «encárgale a Gemini que…». " +
                "También puedes tocar 🎙 Hablar y dictarme, 📷 Leer foto para OCR en el teléfono, " +
                "o Ahorro 14 días para ver la medición real de tokens. " +
                "Para empezar sin comandos, copia o dicta: «mi primera carpeta es ~/Libros», " +
                "«busca abonado en mi carpeta» o «qué hay en mi carpeta» (0 tokens). " +
                "Si aún no me conectas la API, toca Configurar: sin clave igual respondo lo determinista y tu carpeta.");
        handleShareIntent(getIntent());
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
            if (uri != null) runOcr(uri);
        }
    }

    /** Graph section: interconnections of the cerebro, native canvas. */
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
                runOnUiThread(() -> input.setText(text));
            }
            @Override public void onFinal(String text) {
                runOnUiThread(() -> {
                    input.setText("");
                    send(text);
                });
            }
            @Override public void onError(String plainMessage) {
                runOnUiThread(() -> append("Chase", "🎙 " + plainMessage));
            }
        });
    }

    private void toggleSpeech() {
        if (voice.isSpeaking()) {
            voice.stopSpeaking();
            return;
        }
        if (lastAnswer.trim().isEmpty()) {
            Toast.makeText(this, "Todavía no hay respuesta para leer", Toast.LENGTH_SHORT).show();
            return;
        }
        if (!voice.speak(lastAnswer, localeTag())) {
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

    /**
     * OCR text is confirmed by the owner before anything acts on
     * it. Default actions are free; asking the model is explicit.
     */
    private void showOcrPreview(OcrText.Cleaned cleaned, int confidence) {
        EditText preview = new EditText(this);
        preview.setText(cleaned.text);
        preview.setMinLines(4);
        preview.setMaxLines(12);
        String title = cleaned.truncated
                ? "Texto leído (recortado a " + OcrText.MAX_OCR_CHARS + " caracteres)"
                : "Texto leído de la foto";
        if (confidence >= 0) {
            title += " · confianza " + confidence + "%";
        }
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
                        input.setText(prefill);
                    }
                })
                .setNegativeButton("Copiar", (d, w) -> {
                    ClipboardManager cm = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
                    if (cm != null) {
                        cm.setPrimaryClip(ClipData.newPlainText("OCR Chase", preview.getText().toString()));
                        Toast.makeText(this, "Copiado", Toast.LENGTH_SHORT).show();
                    }
                })
                .show();
    }

    @Override
    public void onRequestPermissionsResult(int requestCode, String[] permissions, int[] results) {
        super.onRequestPermissionsResult(requestCode, permissions, results);
        if (requestCode == REQ_MIC) {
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
        }
    }

    private int dp(int v) {
        return (int) (v * getResources().getDisplayMetrics().density);
    }

    private Button button(String label, View.OnClickListener click) {
        Button b = new Button(this);
        b.setText(label);
        b.setAllCaps(false);
        b.setOnClickListener(click);
        return b;
    }

    private void append(String who, String text) {
        chat.append(who + ": " + text + "\n\n");
        scroll.post(() -> scroll.fullScroll(View.FOCUS_DOWN));
    }

    private void send(String msg) {
        if (!msg.startsWith("/")) append("Tú", msg);
        append("Chase", "…");
        io.execute(() -> {
            String answer;
            try {
                answer = engine.ask(msg);
            } catch (Exception e) {
                answer = "No pude ejecutar Chase: " + e.getMessage();
            }
            String a = answer;
            lastAnswer = a;
            runOnUiThread(() -> {
                String current = chat.getText().toString();
                int i = current.lastIndexOf("Chase: …");
                if (i >= 0) {
                    chat.setText(current.substring(0, i));
                }
                append("Chase", a);
            });
        });
    }

    private void toggleService() {
        Intent svc = new Intent(this, ChaseService.class);
        if (serviceOn) {
            stopService(svc);
            serviceOn = false;
            Toast.makeText(this, "Chase detenido en segundo plano", Toast.LENGTH_SHORT).show();
        } else {
            if (Build.VERSION.SDK_INT >= 26) {
                startForegroundService(svc);
            } else {
                startService(svc);
            }
            serviceOn = true;
            Toast.makeText(this, "Chase en marcha: Telegram + cron", Toast.LENGTH_SHORT).show();
        }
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
                        Toast.makeText(this, "Guardado cifrado 🐶", Toast.LENGTH_SHORT).show();
                        send("/status");
                    } catch (Exception e) {
                        Toast.makeText(this, "No pude guardar: " + e.getMessage(), Toast.LENGTH_LONG).show();
                    }
                })
                .setNegativeButton("Cancelar", null)
                .show();
    }

    @Override
    protected void onDestroy() {
        if (voice != null) voice.shutdown();
        io.shutdownNow();
        super.onDestroy();
    }
}
