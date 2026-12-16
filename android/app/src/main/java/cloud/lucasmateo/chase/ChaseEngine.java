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
import java.util.Map;

import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.SecretKey;
import javax.crypto.spec.GCMParameterSpec;

/**
 * Runs the real Chase Go binary, embedded in the APK as
 * libchase.so (native library dir is the one place modern Android
 * lets an app execute its own binary). No WebView, no Termux, no
 * server required: the phone IS the Chase host.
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

    private ProcessBuilder builder(List<String> args) throws Exception {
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
        String apiBase = plainOr("api_base", "https://openrouter.ai/api/v1");
        // Existing legacy configs keep resolving silently; new
        // setups suggest OpenRouter/official/local platforms.
        putEnv(env, "CHASE_PROVIDER", apiBase.contains("7api.st") ? "7api" : plainOr("provider", "openrouter"));
        putEnv(env, "OPENROUTER_API_KEY", getSecret("api_key"));
        if (apiBase.contains("7api.st")) putEnv(env, "SEVENAPI_API_KEY", getSecret("api_key"));
        putEnv(env, "CHASE_API_KEY", getSecret("api_key"));
        // Provider dropdown preset (OpenRouter recommended;
        // official cloud APIs, OmniRoute, local gateways...),
        // with editable base URL + model below.
        putEnv(env, "CHASE_API_BASE", apiBase);
        putEnv(env, "CHASE_MODEL_CHEAP", plainOr("model_cheap", "openrouter/auto"));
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
        return pb;
    }

    private static void putEnv(Map<String, String> env, String k, String v) {
        if (v != null && !v.trim().isEmpty()) env.put(k, v.trim());
    }

    /** One chat turn through the real agent core. Blocking: call off-UI. */
    public String ask(String message) throws Exception {
        List<String> args = new ArrayList<>();
        args.add(message);
        Process p = builder(args).redirectErrorStream(false).start();
        StringBuilder out = new StringBuilder();
        try (BufferedReader r = new BufferedReader(
                new InputStreamReader(p.getInputStream(), StandardCharsets.UTF_8))) {
            String line;
            while ((line = r.readLine()) != null) out.append(line).append('\n');
        }
        StringBuilder err = new StringBuilder();
        try (BufferedReader r = new BufferedReader(
                new InputStreamReader(p.getErrorStream(), StandardCharsets.UTF_8))) {
            String line;
            while ((line = r.readLine()) != null) err.append(line).append('\n');
        }
        int code = p.waitFor();
        String text = out.toString().trim();
        if (text.isEmpty()) {
            text = err.toString().trim();
        }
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
        p.waitFor();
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
}
