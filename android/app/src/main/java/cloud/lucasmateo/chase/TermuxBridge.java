package cloud.lucasmateo.chase;

import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageManager;
import android.os.Build;
import android.os.Bundle;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileWriter;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.InetAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.text.SimpleDateFormat;
import java.util.Arrays;
import java.util.Date;
import java.util.HashSet;
import java.util.Locale;
import java.util.Set;
import java.util.TimeZone;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicInteger;

/**
 * Puente APK <-> Termux (aditivo, reversible; orden de Lucas
 * 2026-12-21). La APK no puede ejecutar binarios del sandbox de
 * Termux: usa el intent oficial RUN_COMMAND de Termux, con el
 * permiso com.termux.permission.RUN_COMMAND concedido solo a
 * Chase y allow-external-apps=true en termux.properties.
 *
 * El proceso Go embebido pide por loopback con token de sesión;
 * aquí hay una segunda allowlist cerrada de binarios termux-*:
 * aunque el token se filtrara en el teléfono, nadie ejecuta un
 * comando arbitrario en Termux por esta vía. Cada intento queda
 * en auditoría NDJSON local con rotación, sin secretos ni texto
 * de SMS/llamadas (solo binario, decisión y duración).
 */
public final class TermuxBridge {
    public static final String PERMISSION = "com.termux.permission.RUN_COMMAND";
    private static final String ACTION_RESULT = "cloud.lucasmateo.chase.TERMUX_RESULT";
    private static final String TERMUX_PREFIX = "/data/data/com.termux/files/usr/bin/";
    private static final long AUDIT_MAX_BYTES = 256 * 1024;

    /** Allowlist cerrada: espejo de internal/campovivo/termuxapi. */
    private static final Set<String> ALLOWED = new HashSet<>(Arrays.asList(
            "termux-battery-status", "termux-brightness", "termux-call-log",
            "termux-camera-info", "termux-camera-photo", "termux-clipboard-get",
            "termux-clipboard-set", "termux-contact-list", "termux-dialog", "termux-download",
            "termux-fingerprint", "termux-infrared-transmit", "termux-job-scheduler",
            "termux-keystore", "termux-location",
            "termux-media-scan", "termux-microphone-record", "termux-nfc",
            "termux-notification", "termux-notification-remove", "termux-open-url",
            "termux-sensor",
            "termux-share", "termux-sms-list", "termux-sms-send",
            "termux-telephony-call", "termux-telephony-cellinfo",
            "termux-telephony-deviceinfo", "termux-toast", "termux-torch",
            "termux-tts-speak", "termux-usb", "termux-vibrate",
            "termux-volume", "termux-wake-lock", "termux-wake-unlock", "termux-wallpaper",
            "termux-wifi-connectioninfo", "termux-wifi-enable",
            "termux-wifi-scaninfo"));

    private static TermuxBridge instance;

    private final Context ctx;
    private volatile String token;
    private final AtomicInteger nextId = new AtomicInteger(1);
    private final ConcurrentHashMap<Integer, Holder> pending = new ConcurrentHashMap<>();
    private ServerSocket server;
    private int port = -1;

    private static final class Holder {
        final CountDownLatch latch = new CountDownLatch(1);
        volatile JSONObject result;
    }

    private TermuxBridge(Context ctx) {
        this.ctx = ctx.getApplicationContext();
        byte[] raw = new byte[24];
        new SecureRandom().nextBytes(raw);
        StringBuilder sb = new StringBuilder();
        for (byte b : raw) sb.append(String.format("%02x", b));
        this.token = sb.toString();
    }

    public static synchronized TermuxBridge get(Context ctx) {
        if (instance == null) instance = new TermuxBridge(ctx);
        return instance;
    }

    public String token() { return token; }

    public boolean termuxInstalled() { return installed("com.termux"); }
    public boolean termuxApiInstalled() { return installed("com.termux.api"); }
    public boolean permissionGranted() {
        return ctx.checkSelfPermission(PERMISSION) == PackageManager.PERMISSION_GRANTED;
    }
    public boolean panico() {
        return ctx.getSharedPreferences("chase", Context.MODE_PRIVATE)
                .getBoolean("puente_panico", false);
    }
    public void setPanico(boolean on) {
        ctx.getSharedPreferences("chase", Context.MODE_PRIVATE)
                .edit().putBoolean("puente_panico", on).apply();
        if (on) setModoCampo(false);
    }
    /** Rotación de emparejamiento: token nuevo; el Go viejo deja de valer. */
    public synchronized String rotarToken() {
        byte[] raw = new byte[24];
        new SecureRandom().nextBytes(raw);
        StringBuilder sb = new StringBuilder();
        for (byte b : raw) sb.append(String.format("%02x", b));
        token = sb.toString();
        return token;
    }
    /** Termux y Termux:API deben venir de la misma fuente/firma. */
    public boolean firmasCompatibles() {
        try {
            return ctx.getPackageManager().checkSignatures("com.termux", "com.termux.api")
                    == PackageManager.SIGNATURE_MATCH;
        } catch (Exception e) {
            return false;
        }
    }
    private final ConcurrentHashMap<String, JSONObject> idempotentes = new ConcurrentHashMap<>();

    public boolean modoCampo() {
        return ctx.getSharedPreferences("chase", Context.MODE_PRIVATE)
                .getBoolean("modo_campo", false);
    }
    public void setModoCampo(boolean on) {
        ctx.getSharedPreferences("chase", Context.MODE_PRIVATE)
                .edit().putBoolean("modo_campo", on).apply();
    }

    private boolean installed(String pkg) {
        try {
            ctx.getPackageManager().getPackageInfo(pkg, 0);
            return true;
        } catch (Exception e) {
            return false;
        }
    }

    public JSONObject estado() throws Exception {
        JSONObject o = new JSONObject();
        o.put("termux_instalado", termuxInstalled());
        o.put("termux_api_instalado", termuxApiInstalled());
        o.put("permiso_run_command", permissionGranted());
        o.put("modo_campo", modoCampo());
        o.put("panico", panico());
        o.put("firmas_compatibles", firmasCompatibles());
        o.put("latido", System.currentTimeMillis());
        return o;
    }

    /** Arranca el loopback una sola vez; devuelve la URL base. */
    public synchronized String start() throws Exception {
        if (server != null && !server.isClosed()) return url();
        registerReceiver();
        server = new ServerSocket(0, 8, InetAddress.getByName("127.0.0.1"));
        port = server.getLocalPort();
        Thread t = new Thread(this::serveLoop, "chase-termux-bridge");
        t.setDaemon(true);
        t.start();
        return url();
    }

    private String url() { return "http://127.0.0.1:" + port; }

    private void registerReceiver() {
        BroadcastReceiver receiver = new BroadcastReceiver() {
            @Override public void onReceive(Context c, Intent intent) {
                int id = intent.getIntExtra("execution_id", -1);
                Holder h = pending.remove(id);
                if (h == null) return;
                JSONObject o = new JSONObject();
                try {
                    Bundle b = intent.getBundleExtra("result");
                    if (b == null) {
                        o.put("error", "Termux no devolvió resultado (¿allow-external-apps=true?)");
                    } else {
                        o.put("stdout", b.getString("stdout", ""));
                        o.put("stderr", b.getString("stderr", ""));
                        o.put("codigo", b.getInt("exitCode", -1));
                        int err = b.getInt("err", -1);
                        String errmsg = b.getString("errmsg", "");
                        if (err != -1 && errmsg != null && !errmsg.isEmpty()) {
                            o.put("error", errmsg);
                        }
                    }
                } catch (Exception e) {
                    try { o.put("error", "resultado ilegible: " + e.getMessage()); }
                    catch (Exception ignored) {}
                }
                h.result = o;
                h.latch.countDown();
            }
        };
        IntentFilter filter = new IntentFilter(ACTION_RESULT);
        if (Build.VERSION.SDK_INT >= 33) {
            ctx.registerReceiver(receiver, filter, Context.RECEIVER_NOT_EXPORTED);
        } else {
            ctx.registerReceiver(receiver, filter);
        }
    }

    private void serveLoop() {
        while (server != null && !server.isClosed()) {
            try {
                Socket s = server.accept();
                Thread t = new Thread(() -> handle(s), "chase-termux-bridge-conn");
                t.setDaemon(true);
                t.start();
            } catch (Exception e) {
                return;
            }
        }
    }

    private void handle(Socket s) {
        long started = System.currentTimeMillis();
        String binario = "";
        String decision = "deny";
        try (Socket sock = s) {
            sock.setSoTimeout(120_000);
            BufferedReader in = new BufferedReader(
                    new InputStreamReader(sock.getInputStream(), StandardCharsets.UTF_8));
            String line = in.readLine();
            if (line == null) return;
            String[] parts = line.split(" ");
            String method = parts.length > 0 ? parts[0] : "";
            String path = parts.length > 1 ? parts[1] : "";
            int contentLength = 0;
            String givenToken = "";
            while ((line = in.readLine()) != null && !line.isEmpty()) {
                String low = line.toLowerCase(Locale.ROOT);
                if (low.startsWith("content-length:")) {
                    contentLength = Integer.parseInt(line.substring(15).trim());
                } else if (low.startsWith("x-chase-bridge-token:")) {
                    givenToken = line.substring(21).trim();
                }
            }
            if (!MessageDigest.isEqual(token.getBytes(StandardCharsets.UTF_8),
                    givenToken.getBytes(StandardCharsets.UTF_8))) {
                reply(sock, 401, "{\"error\":\"token de sesión inválido\"}");
                audit(binario, decision, started);
                return;
            }
            if ("GET".equals(method) && "/estado".equals(path)) {
                reply(sock, 200, estado().toString());
                return;
            }
            if (!"POST".equals(method) || !"/ejecutar".equals(path)) {
                reply(sock, 404, "{\"error\":\"ruta no declarada\"}");
                return;
            }
            char[] buf = new char[Math.min(contentLength, 128 * 1024)];
            int read = 0;
            while (read < buf.length) {
                int n = in.read(buf, read, buf.length - read);
                if (n < 0) break;
                read += n;
            }
            JSONObject req = new JSONObject(new String(buf, 0, read));
            binario = req.optString("binario", "");
            JSONArray argsJson = req.optJSONArray("args");
            String[] args = new String[argsJson == null ? 0 : argsJson.length()];
            for (int i = 0; i < args.length; i++) args[i] = argsJson.optString(i, "");
            String idem = req.optString("idempotencia", "");
            JSONObject result;
            if (!idem.isEmpty() && idempotentes.containsKey(idem)) {
                result = idempotentes.get(idem);
                decision = "idempotente";
            } else {
                result = ejecutar(binario, args);
                if (!idem.isEmpty() && !result.has("error")) {
                    if (idempotentes.size() > 128) idempotentes.clear();
                    idempotentes.put(idem, result);
                }
            }
            if (!"idempotente".equals(decision)) {
                decision = result.has("error") ? "error" : "allow";
            }
            reply(sock, 200, result.toString());
        } catch (Exception e) {
            // El socket ya se cerró (try-with-resources); el error
            // queda en auditoría y Go degrada declarando.
            decision = "error";
        } finally {
            if (!binario.isEmpty()) audit(binario, decision, started);
        }
    }

    private void reply(Socket s, int code, String body) throws Exception {
        byte[] bytes = body.getBytes(StandardCharsets.UTF_8);
        OutputStream out = s.getOutputStream();
        out.write(("HTTP/1.1 " + code + " OK\r\nContent-Type: application/json\r\n"
                + "Content-Length: " + bytes.length + "\r\nConnection: close\r\n\r\n")
                .getBytes(StandardCharsets.UTF_8));
        out.write(bytes);
        out.flush();
    }

    /** Dispara el intent oficial y espera el resultado acotado. */
    public JSONObject ejecutar(String binario, String[] args) throws Exception {
        if (!ALLOWED.contains(binario)) {
            return new JSONObject().put("error", "binario no declarado en el puente: " + binario);
        }
        return ejecutarInterno(binario, args, 110);
    }

    /**
     * Importación de la configuración que el dueño ya hizo en Termux
     * (chase setup): comando FIJO, solo desde la UI Java de la APK,
     * nunca alcanzable por el loopback del Go embebido. La APK y
     * Termux viven en sandboxes distintos y la APK no puede leer el
     * chase.env de Termux; sin esto configuraba en Termux y la APK
     * seguía en degradado sin modelo (Lucas, 2026-12-21).
     */
    public JSONObject importarConfigTermux() throws Exception {
        JSONObject r = ejecutarInterno("chase", new String[]{"exportar-config-apk"}, 20);
        audit("chase-exportar-config", r.has("error") ? "error" : "allow",
                System.currentTimeMillis());
        return r;
    }

    private JSONObject ejecutarInterno(String binario, String[] args, int timeoutSeg) throws Exception {
        if (panico()) {
            return new JSONObject().put("error",
                    "modo pánico activo: puente apagado por el dueño en el panel Termux");
        }
        if (!termuxInstalled()) {
            return new JSONObject().put("error", "Termux no está instalado (F-Droid)");
        }
        if (!permissionGranted()) {
            return new JSONObject().put("error",
                    "falta el permiso «Ejecutar comandos en el entorno de Termux» para Chase");
        }
        int id = nextId.getAndIncrement();
        Holder holder = new Holder();
        pending.put(id, holder);
        Intent resultIntent = new Intent(ACTION_RESULT);
        resultIntent.setPackage(ctx.getPackageName());
        resultIntent.putExtra("execution_id", id);
        int flags = PendingIntent.FLAG_UPDATE_CURRENT;
        if (Build.VERSION.SDK_INT >= 31) flags |= PendingIntent.FLAG_MUTABLE;
        PendingIntent pendingIntent = PendingIntent.getBroadcast(ctx, id, resultIntent, flags);

        Intent intent = new Intent();
        intent.setClassName("com.termux", "com.termux.app.RunCommandService");
        intent.setAction("com.termux.RUN_COMMAND");
        intent.putExtra("com.termux.RUN_COMMAND_PATH", TERMUX_PREFIX + binario);
        intent.putExtra("com.termux.RUN_COMMAND_ARGUMENTS", args);
        intent.putExtra("com.termux.RUN_COMMAND_WORKDIR", "/data/data/com.termux/files/home");
        intent.putExtra("com.termux.RUN_COMMAND_BACKGROUND", true);
        intent.putExtra("com.termux.RUN_COMMAND_PENDING_INTENT", pendingIntent);
        intent.putExtra("com.termux.RUN_COMMAND_LABEL", "Chase: " + binario);
        try {
            ctx.startService(intent);
        } catch (Exception e) {
            pending.remove(id);
            return new JSONObject().put("error", "Termux rechazó el intent: " + e.getMessage());
        }
        // Foto/GPS pueden tardar; el contexto Go acota por capacidad.
        if (!holder.latch.await(timeoutSeg, TimeUnit.SECONDS)) {
            pending.remove(id);
            return new JSONObject().put("error",
                    "Termux no respondió a tiempo (¿allow-external-apps=true y Termux despierto?)");
        }
        return holder.result;
    }

    /** Auditoría NDJSON local con rotación; sin argumentos ni secretos. */
    private synchronized void audit(String binario, String decision, long started) {
        try {
            File f = new File(ctx.getFilesDir(), "termux-audit.ndjson");
            if (f.exists() && f.length() > AUDIT_MAX_BYTES) {
                File old = new File(ctx.getFilesDir(), "termux-audit.ndjson.1");
                //noinspection ResultOfMethodCallIgnored
                old.delete();
                //noinspection ResultOfMethodCallIgnored
                f.renameTo(old);
            }
            SimpleDateFormat fmt = new SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss'Z'", Locale.ROOT);
            fmt.setTimeZone(TimeZone.getTimeZone("UTC"));
            JSONObject o = new JSONObject();
            o.put("ts", fmt.format(new Date()));
            o.put("via", "apk-puente");
            o.put("binario", binario);
            o.put("decision", decision);
            o.put("duracion_ms", System.currentTimeMillis() - started);
            try (FileWriter w = new FileWriter(f, true)) {
                w.write(o.toString() + "\n");
            }
        } catch (Exception ignored) {
            // La auditoría nunca tumba la capacidad.
        }
    }

    public String auditTail(int lines) {
        try {
            File f = new File(ctx.getFilesDir(), "termux-audit.ndjson");
            if (!f.exists()) return "(sin intentos registrados todavía)";
            java.util.List<String> all = java.nio.file.Files.readAllLines(
                    f.toPath(), StandardCharsets.UTF_8);
            int from = Math.max(0, all.size() - lines);
            return String.join("\n", all.subList(from, all.size()));
        } catch (Exception e) {
            return "(auditoría ilegible: " + e.getMessage() + ")";
        }
    }
}
