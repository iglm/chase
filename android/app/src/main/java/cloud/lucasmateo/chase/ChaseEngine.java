package cloud.lucasmateo.chase;

import android.content.Context;
import android.content.SharedPreferences;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.util.Base64;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.security.KeyStore;
import java.util.ArrayList;
import java.util.List;
import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.CountDownLatch;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import java.util.concurrent.TimeUnit;

import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.SecretKey;
import javax.crypto.spec.GCMParameterSpec;

/**
 * Runs the real Chase Go binary, embedded in the APK as
 * libchase.so (native library dir is the one place modern Android
 * lets an app execute its own binary). The APK shows the exact same
 * embedded desktop UI as Windows, served by that binary only on
 * loopback and displayed in a WebView: no parallel phone frontend,
 * no Termux and no external server required.
 *
 * Secrets (API key, Telegram token) are encrypted with an
 * Android Keystore AES-GCM key and only decrypted into the child
 * process environment. They never touch disk in plain text.
 */
public final class ChaseEngine {
    private static final String PREFS = "chase";
    private static final String KEY_ALIAS = "chase-secrets";

    private final Context ctx;

    public ChaseEngine(Context ctx) {
        this.ctx = ctx.getApplicationContext();
    }

    public File cerebroDir() { return new File(ctx.getFilesDir(), "cerebro"); }
    public File ledger() { return new File(ctx.getFilesDir(), "ledger.jsonl"); }
    public File sharedDir() { return new File(ctx.getFilesDir(), "encargos"); }

    public String binaryPath() {
        return new File(ctx.getApplicationInfo().nativeLibraryDir, "libchase.so").getAbsolutePath();
    }

    /** First run: seed the cerebro memory from APK assets. */
    public synchronized void ensureCerebro() throws Exception {
        File mem = new File(cerebroDir(), "MEMORY.md");
        if (mem.exists()) return;
        copyAsset("cerebro/MEMORY.md", mem);
        copyAsset("cerebro/memory/topics/presupuesto.md",
                new File(cerebroDir(), "memory/topics/presupuesto.md"));
        //noinspection ResultOfMethodCallIgnored
        sharedDir().mkdirs();
    }

    private void copyAsset(String asset, File dest) throws Exception {
        //noinspection ResultOfMethodCallIgnored
        dest.getParentFile().mkdirs();
        try (InputStream in = ctx.getAssets().open(asset);
             FileOutputStream out = new FileOutputStream(dest)) {
            byte[] buf = new byte[8192];
            int n;
            while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
        }
    }

    // --- settings ---------------------------------------------------

    public SharedPreferences prefs() {
        return ctx.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    public void putSecret(String name, String value) throws Exception {
        SharedPreferences.Editor e = prefs().edit();
        if (value == null || value.trim().isEmpty()) {
            e.remove(name);
        } else {
            e.putString(name, encrypt(value.trim()));
        }
        e.apply();
    }

    public String getSecret(String name) {
        String stored = prefs().getString(name, null);
        if (stored == null) return "";
        try {
            return decrypt(stored);
        } catch (Exception ex) {
            return "";
        }
    }

    /** True when a secret is stored, without decrypting it into UI. */
    public boolean hasSecret(String name) {
        String stored = prefs().getString(name, null);
        return stored != null && !stored.isEmpty();
    }

    /** True when a stored secret exists but cannot be decrypted
     *  (Keystore failure / partial restore). The UI must say so
     *  instead of showing an empty field that erases it on save. */
    public boolean secretUnreadable(String name) {
        return hasSecret(name) && getSecret(name).isEmpty();
    }

    /** Save only when the user typed a replacement: an empty field
     *  keeps the stored secret, never deletes it silently. */
    public void putSecretIfPresent(String name, String value) throws Exception {
        if (value != null && !value.trim().isEmpty()) putSecret(name, value);
    }

    public void putPlain(String name, String value) {
        prefs().edit().putString(name, value == null ? "" : value.trim()).apply();
    }

    public String getPlain(String name) {
        return prefs().getString(name, "");
    }

    public String plainOr(String name, String def) {
        String v = getPlain(name);
        return v.trim().isEmpty() ? def : v.trim();
    }

    private SecretKey keystoreKey() throws Exception {
        KeyStore ks = KeyStore.getInstance("AndroidKeyStore");
        ks.load(null);
        if (ks.containsAlias(KEY_ALIAS)) {
            return (SecretKey) ks.getKey(KEY_ALIAS, null);
        }
        KeyGenerator gen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore");
        gen.init(new KeyGenParameterSpec.Builder(KEY_ALIAS,
                KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .build());
        return gen.generateKey();
    }

    private String encrypt(String plain) throws Exception {
        Cipher c = Cipher.getInstance("AES/GCM/NoPadding");
        c.init(Cipher.ENCRYPT_MODE, keystoreKey());
        byte[] iv = c.getIV();
        byte[] data = c.doFinal(plain.getBytes(StandardCharsets.UTF_8));
        return Base64.encodeToString(iv, Base64.NO_WRAP) + ":" +
                Base64.encodeToString(data, Base64.NO_WRAP);
    }

    private String decrypt(String stored) throws Exception {
        String[] parts = stored.split(":", 2);
        Cipher c = Cipher.getInstance("AES/GCM/NoPadding");
        c.init(Cipher.DECRYPT_MODE, keystoreKey(),
                new GCMParameterSpec(128, Base64.decode(parts[0], Base64.NO_WRAP)));
        return new String(c.doFinal(Base64.decode(parts[1], Base64.NO_WRAP)), StandardCharsets.UTF_8);
    }

    // --- process ----------------------------------------------------

    /**
     * Si la APK no tiene clave propia, importa la configuración que
     * el dueño ya hizo en Termux (chase setup) por el puente fijo y
     * la guarda cifrada en el Keystore. Devuelve true si quedó clave.
     */
    /** Claves de proveedor del catálogo que la APK sabe guardar. */
    static final String[] CLAVES_PROVEEDOR = {
            "OPENROUTER_API_KEY", "SEVENAPI_API_KEY", "NINE_ROUTER_API_KEY",
            "OMNI_API_KEY", "GEMINI_API_KEY", "OPENAI_API_KEY", "GROQ_API_KEY",
            "TOGETHER_API_KEY", "HF_TOKEN", "DEEPSEEK_API_KEY", "MISTRAL_API_KEY",
            "XAI_API_KEY", "OMNIROUTE_API_KEY", "LITELLM_API_KEY", "OLLAMA_API_KEY",
            "LMSTUDIO_API_KEY", "FREELLM_API_KEY", "FREELM_API_KEY",
            "LLAMACPP_API_KEY", "LOCALAI_API_KEY", "VLLM_API_KEY", "JAN_API_KEY",
            "GPT4ALL_API_KEY", "CHASE_API_KEY"};

    /** Config propia USABLE: una clave guardada pero indescifrable
     *  (Keystore/restore parcial) no bloquea la importación para
     *  siempre; se puede reemplazar importando de Termux. */
    public boolean tieneConfigPropia() {
        if (!getSecret("api_key").isEmpty() || !getSecret("gemini_key").isEmpty()) return true;
        for (String k : CLAVES_PROVEEDOR) if (!getSecret("env_" + k).isEmpty()) return true;
        return false;
    }

    /** Resultado declarado de importar: qué entró (proveedor y
     *  nombres de clave, jamás valores) o qué eslabón faltó. */
    public static final class ImportResult {
        public final boolean ok;
        public final String mensaje;
        ImportResult(boolean ok, String mensaje) { this.ok = ok; this.mensaje = mensaje; }
    }

    public boolean importarConfigTermux() {
        return importarConfigTermuxDetalle(false).ok;
    }

    /** forzar=true es el botón explícito del dueño: reimporta aunque
     *  ya haya configuración, y declara el resultado. Sin forzar, la
     *  automática nunca pisa una configuración propia usable. */
    public ImportResult importarConfigTermuxDetalle(boolean forzar) {
        if (!forzar && tieneConfigPropia())
            return new ImportResult(true, "Ya tienes configuración en la APK; no la pisé.");
        try {
            TermuxBridge bridge = TermuxBridge.get(ctx);
            if (!bridge.termuxInstalled())
                return new ImportResult(false, "Falta el eslabón Termux: no está instalado (instálalo de F-Droid) o configura Chase adentro de la APK.");
            if (!bridge.permissionGranted())
                return new ImportResult(false, "Falta el eslabón permiso: concede «Ejecutar comandos en el entorno de Termux» a Chase (botón «Pedir permiso RUN_COMMAND» del panel Termux).");
            if (bridge.panico())
                return new ImportResult(false, "Falta el eslabón puente: el modo pánico está activo en el panel Termux; apágalo para importar.");
            org.json.JSONObject r = bridge.importarConfigTermux();
            if (r.has("error"))
                return new ImportResult(false, "Termux no entregó la configuración: " + r.optString("error")
                        + " Revisa allow-external-apps=true, reinicia Termux una vez y actualiza Chase en Termux con /update.");
            String stdout = r.optString("stdout", "").trim();
            org.json.JSONObject cfg;
            try {
                cfg = new org.json.JSONObject(stdout.isEmpty() ? "{}" : stdout);
            } catch (Exception e) {
                return new ImportResult(false, "Termux respondió algo ilegible al exportar (código "
                        + r.optInt("codigo", -1) + "); actualiza Chase en Termux con /update y reintenta.");
            }
            java.util.List<String> importadas = new java.util.ArrayList<>();
            for (String k : CLAVES_PROVEEDOR) {
                String v = cfg.optString(k, "");
                if (!v.isEmpty()) { putSecret("env_" + k, v); importadas.add(k); }
            }
            if (importadas.isEmpty())
                return new ImportResult(false, "Termux respondió, pero su Chase no trajo ninguna clave: corre «chase setup» en Termux (o /update si es viejo) y toca importar otra vez.");
            // Compatibilidad con la configuración propia anterior.
            String key = cfg.optString("OPENROUTER_API_KEY", "");
            if (key.isEmpty()) key = cfg.optString("CHASE_API_KEY", "");
            if (key.isEmpty()) key = cfg.optString("SEVENAPI_API_KEY", "");
            if (!key.isEmpty()) putSecret("api_key", key);
            if (!cfg.optString("GEMINI_API_KEY", "").isEmpty())
                putSecret("gemini_key", cfg.optString("GEMINI_API_KEY"));
            String[][] planos = {{"CHASE_PROVIDER", "provider"},
                    {"CHASE_API_BASE", "api_base"}, {"CHASE_MODEL_CHEAP", "model_cheap"},
                    {"CHASE_MODEL_STRONG", "model_strong"},
                    {"CHASE_FALLBACK_MODELS", "fallback_models"},
                    {"CHASE_GEMINI_MODEL", "gemini_model"}};
            for (String[] par : planos) {
                if (!cfg.optString(par[0], "").isEmpty()) putPlain(par[1], cfg.optString(par[0]));
            }
            // Gemini sola sin proveedor declarado manda como google:
            // dejar el openrouter por defecto sin clave la descartaba.
            boolean hayGemini = !cfg.optString("GEMINI_API_KEY", "").isEmpty();
            boolean hayOtra = importadas.size() > (hayGemini ? 1 : 0);
            String proveedor = ImportTermuxLogic.proveedorImportado(
                    cfg.optString("CHASE_PROVIDER", ""), hayGemini, hayOtra);
            if ("google".equals(proveedor)
                    && cfg.optString("CHASE_PROVIDER", "").isEmpty()) {
                putPlain("provider", "google");
                if (cfg.optString("CHASE_API_BASE", "").isEmpty())
                    putPlain("api_base",
                            "https://generativelanguage.googleapis.com/v1beta/openai");
            }
            if (!cfg.optString("CHASE_FALLBACKS", "").isEmpty())
                putSecret("fallback_chain", cfg.optString("CHASE_FALLBACKS"));
            String quien = proveedor.isEmpty() ? "tu proveedor de Termux" : proveedor;
            return new ImportResult(true, "Importé de Termux: proveedor " + quien
                    + ", claves " + String.join(", ", importadas)
                    + " (guardadas cifradas). Reinicio Chase para usarlas.");
        } catch (Exception e) {
            return new ImportResult(false, "No pude importar de Termux: " + e.getMessage());
        }
    }

    private ProcessBuilder builder(List<String> args) throws Exception {
        return builder(args, null);
    }

    private ProcessBuilder builder(List<String> args, Map<String, String> extraEnv) throws Exception {
        ensureCerebro();
        List<String> cmd = new ArrayList<>();
        cmd.add(binaryPath());
        cmd.add("-cerebro");
        cmd.add(cerebroDir().getAbsolutePath());
        cmd.add("-ledger");
        cmd.add(ledger().getAbsolutePath());
        cmd.addAll(args);
        ProcessBuilder pb = new ProcessBuilder(cmd);
        pb.directory(ctx.getFilesDir());
        Map<String, String> env = pb.environment();
        env.put("HOME", ctx.getFilesDir().getAbsolutePath());
        env.put("TMPDIR", ctx.getCacheDir().getAbsolutePath());
        env.put("CHASE_TZ", java.util.TimeZone.getDefault().getID());
        env.put("CHASE_SHARED_DIR", sharedDir().getAbsolutePath());
        // Puente APK<->Termux (aditivo): el Go embebido usa las
        // capacidades Termux:API por la capa Java; si el puente no
        // arranca, Chase sigue igual y degrada declarando.
        env.put("CHASE_ANDROID_APK", "1");
        try {
            TermuxBridge bridge = TermuxBridge.get(ctx);
            env.put("CHASE_TERMUX_BRIDGE_URL", bridge.start());
            env.put("CHASE_TERMUX_BRIDGE_TOKEN", bridge.token());
            if (bridge.modoCampo()) env.put("CHASE_MODO_CAMPO", "1");
        } catch (Exception ignored) {
            // Sin puente en esta sesión; la app no se cae por eso.
        }
        for (String k : CLAVES_PROVEEDOR) putEnv(env, k, getSecret("env_" + k));
        String provider = getPlain("provider").trim();
        String apiBase = getPlain("api_base").trim();
        // Rescate Gemini: clave presente pero proveedor guardado
        // openrouter sin su clave (ajustes guardados sin clave, o
        // importación anterior a medias) dejaba el binario degradado
        // descartando Gemini. Gemini manda como principal.
        boolean hayClaveProveedor = !getSecret("api_key").isEmpty()
                || !getSecret("env_OPENROUTER_API_KEY").isEmpty()
                || !getSecret("env_CHASE_API_KEY").isEmpty();
        if (ImportTermuxLogic.geminiManda(provider,
                !getSecret("gemini_key").isEmpty()
                        || !getSecret("env_GEMINI_API_KEY").isEmpty(),
                hayClaveProveedor)) {
            provider = "google";
            apiBase = "https://generativelanguage.googleapis.com/v1beta/openai";
            if (getPlain("model_cheap").trim().isEmpty()
                    || "openrouter/auto".equals(getPlain("model_cheap").trim()))
                putPlain("model_cheap", plainOr("gemini_model", "gemini-3.1-flash-lite"));
        }
        if (provider.isEmpty() && apiBase.isEmpty()) {
            // Sin configuración importada ni propia: valores de la
            // pantalla de ajustes (OpenRouter recomendado).
            apiBase = "https://openrouter.ai/api/v1";
            provider = "openrouter";
            putEnv(env, "CHASE_MODEL_CHEAP", plainOr("model_cheap", "openrouter/auto"));
        } else {
            // Proveedor importado de Termux (p. ej. Gemini): no
            // pisarlo con la base ni el modelo de OpenRouter.
            putEnv(env, "CHASE_MODEL_CHEAP", getPlain("model_cheap"));
        }
        putEnv(env, "CHASE_PROVIDER", apiBase.contains("7api.st") ? "7api" : provider);
        if (!getSecret("api_key").isEmpty()) {
            putEnv(env, "OPENROUTER_API_KEY", getSecret("api_key"));
            if (apiBase.contains("7api.st")) putEnv(env, "SEVENAPI_API_KEY", getSecret("api_key"));
            putEnv(env, "CHASE_API_KEY", getSecret("api_key"));
        }
        putEnv(env, "CHASE_API_BASE", apiBase);
        putEnv(env, "CHASE_MODEL_STRONG", getPlain("model_strong"));
        // Automatic fallback chain, Hermes-style.
        putEnv(env, "CHASE_FALLBACK_MODELS", getPlain("fallback_models"));
        putEnv(env, "CHASE_FALLBACKS", getSecret("fallback_chain"));
        // Google API: compatibility option only; OpenRouter stays recommended.
        putEnv(env, "GEMINI_API_KEY", getSecret("gemini_key"));
        putEnv(env, "CHASE_GEMINI_MODEL", plainOr("gemini_model", "gemini-3.1-flash-lite"));
        putEnv(env, "CHASE_TELEGRAM_BOT_TOKEN", getSecret("telegram_token"));
        putEnv(env, "CHASE_TELEGRAM_OWNER_IDS", getPlain("owner_id"));
        putEnv(env, "CHASE_TELEGRAM_ALLOWED_IDS", getPlain("owner_id"));
        putEnv(env, "CHASE_SEARXNG_URL", getPlain("searxng_url"));
        putEnv(env, "CHASE_BRAVE_API_KEY", getSecret("brave_key"));
        putEnv(env, "CHASE_TAVILY_API_KEY", getSecret("tavily_key"));
        putEnv(env, "CHASE_GEMBRIDGE_URL", getPlain("gembridge_url"));
        putEnv(env, "CHASE_CONNECTORS_JSON", getSecret("connectors_json"));
        if (extraEnv != null) env.putAll(extraEnv);
        return pb;
    }

    private static void putEnv(Map<String, String> env, String k, String v) {
        if (v != null && !v.trim().isEmpty()) env.put(k, v.trim());
    }

    /** Cap per stream so a runaway child cannot OOM a humble phone. */
    private static final int MAX_STREAM_CHARS = 2_000_000;
    private static final long ASK_TIMEOUT_MINUTES = 15;

    /** Drain one stream on its own thread. Reading stdout to EOF
     *  before touching stderr deadlocks: the child blocks writing
     *  >64 KB of stderr while Java waits for stdout that never
     *  closes. Both streams are always drained concurrently. */
    private static Thread drain(InputStream in, StringBuilder sink) {
        Thread t = new Thread(() -> {
            try (BufferedReader r = new BufferedReader(
                    new InputStreamReader(in, StandardCharsets.UTF_8))) {
                String line;
                while ((line = r.readLine()) != null) {
                    synchronized (sink) {
                        if (sink.length() < MAX_STREAM_CHARS) {
                            sink.append(line).append('\n');
                        }
                    }
                }
            } catch (Exception ignored) {
                // Stream closed by process exit/destroy: keep what we have.
            }
        }, "chase-stream-drain");
        t.setDaemon(true);
        t.start();
        return t;
    }

    /** One chat turn through the real agent core. Blocking: call off-UI. */
    public String ask(String message) throws Exception {
        List<String> args = new ArrayList<>();
        args.add(message);
        Process p = builder(args).redirectErrorStream(false).start();
        StringBuilder out = new StringBuilder();
        StringBuilder err = new StringBuilder();
        Thread outThread = drain(p.getInputStream(), out);
        Thread errThread = drain(p.getErrorStream(), err);
        boolean finished = p.waitFor(ASK_TIMEOUT_MINUTES, TimeUnit.MINUTES);
        if (!finished) {
            p.destroy();
            if (!p.waitFor(5, TimeUnit.SECONDS)) p.destroyForcibly();
        }
        outThread.join(5000);
        errThread.join(5000);
        String text;
        synchronized (out) { text = out.toString().trim(); }
        if (text.isEmpty()) {
            synchronized (err) { text = err.toString().trim(); }
        }
        if (!finished) {
            String note = "Chase tardó demasiado y lo detuve para que no quedara colgado. "
                    + "Si era una misión larga, pídela por Telegram o divídela en pasos.";
            return text.isEmpty() ? note : text + "\n\n" + note;
        }
        int code = p.exitValue();
        if (code != 0 && text.isEmpty()) {
            text = "Chase no pudo responder (código " + code + "). Revisa Configurar.";
        }
        return text;
    }

    /** Knowledge graph JSON from the Go core, local, 0 tokens. */
    public String graphJson() throws Exception {
        List<String> args = new ArrayList<>();
        args.add("-graph-json");
        Process p = builder(args).redirectErrorStream(true).start();
        StringBuilder out = new StringBuilder();
        try (BufferedReader r = new BufferedReader(
                new InputStreamReader(p.getInputStream(), StandardCharsets.UTF_8))) {
            String line;
            while ((line = r.readLine()) != null) out.append(line).append('\n');
        }
        if (!p.waitFor(2, TimeUnit.MINUTES)) {
            p.destroyForcibly();
            return "";
        }
        return out.toString().trim();
    }

    /** Long-running channel process (-telegram / -scheduler). */
    public Process startDaemon(String flag) throws Exception {
        List<String> args = new ArrayList<>();
        args.add(flag);
        ProcessBuilder pb = builder(args);
        pb.redirectErrorStream(true);
        pb.redirectOutput(ProcessBuilder.Redirect.appendTo(
                new File(ctx.getFilesDir(), "chase-daemon.log")));
        return pb.start();
    }

    /** A running embedded desktop server plus its one-time local URL. */
    public static final class DesktopSession {
        public final Process process;
        public final String url;

        private DesktopSession(Process process, String url) {
            this.process = process;
            this.url = url;
        }

        public void stop() {
            process.destroy();
            try {
                if (!process.waitFor(3, TimeUnit.SECONDS)) process.destroyForcibly();
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                process.destroyForcibly();
            }
        }
    }

    private static final Pattern DESKTOP_URL = Pattern.compile(
            "http://127\\.0\\.0\\.1:\\d+/\\?token=[0-9a-fA-F]+");

    /**
     * Starts the same desktop server used on Windows. Port 0 lets
     * Android assign a free loopback port; the random token in the
     * printed URL is consumed only by this app's WebView. Blocking:
     * call off the UI thread.
     */
    public DesktopSession startDesktop() throws Exception {
        List<String> args = new ArrayList<>();
        args.add("desktop");
        Map<String, String> env = new HashMap<>();
        env.put("CHASE_DESKTOP_NO_OPEN", "1");
        env.put("CHASE_DESKTOP_PORT", "0");
        ProcessBuilder pb = builder(args, env);
        pb.redirectError(ProcessBuilder.Redirect.appendTo(
                new File(ctx.getFilesDir(), "chase-desktop.log")));
        Process process = pb.start();

        StringBuilder seen = new StringBuilder();
        String[] found = new String[1];
        CountDownLatch ready = new CountDownLatch(1);
        Thread reader = new Thread(() -> {
            try (BufferedReader r = new BufferedReader(new InputStreamReader(
                    process.getInputStream(), StandardCharsets.UTF_8))) {
                String line;
                while ((line = r.readLine()) != null) {
                    synchronized (seen) {
                        if (seen.length() < 20000) seen.append(line).append('\n');
                    }
                    Matcher m = DESKTOP_URL.matcher(line);
                    if (found[0] == null && m.find()) {
                        found[0] = m.group();
                        ready.countDown();
                    }
                }
            } catch (Exception ignored) {
                // Process exit/destroy closes the stream; handled below.
            } finally {
                ready.countDown();
            }
        }, "chase-desktop-url");
        reader.setDaemon(true);
        reader.start();

        if (!ready.await(25, TimeUnit.SECONDS) || found[0] == null) {
            process.destroyForcibly();
            String detail;
            synchronized (seen) { detail = seen.toString().trim(); }
            throw new IllegalStateException(detail.isEmpty()
                    ? "el servidor local de Chase no anunció su dirección"
                    : detail);
        }
        return new DesktopSession(process, found[0]);
    }
}
