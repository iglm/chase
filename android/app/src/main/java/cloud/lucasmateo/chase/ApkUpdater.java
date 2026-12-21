package cloud.lucasmateo.chase;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;
import android.widget.Toast;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.concurrent.ExecutorService;

/**
 * Botón «Buscar y aplicar actualizaciones» de la APK (orden de
 * Lucas, 2026-12-21). Consulta la última release de iglm/chase,
 * compara con la versión instalada, descarga Chase.apk, verifica
 * su SHA-256 contra SHA256SUMS.txt de la misma release y lanza el
 * instalador de Android para que el dueño confirme. Nunca instala
 * en silencio ni borra la app actual: Android actualiza encima
 * conservando datos si la firma coincide.
 */
final class ApkUpdater {
    private static final String LATEST =
            "https://api.github.com/repos/iglm/chase/releases/latest";

    private ApkUpdater() {}

    static void check(Activity act, ExecutorService io) {
        Toast.makeText(act, "Buscando actualizaciones de Chase…", Toast.LENGTH_SHORT).show();
        io.execute(() -> {
            try {
                JSONObject rel = new JSONObject(httpText(LATEST));
                String tag = rel.optString("tag_name", "");
                String apkUrl = "", sumsUrl = "";
                JSONArray assets = rel.optJSONArray("assets");
                if (assets != null) {
                    for (int i = 0; i < assets.length(); i++) {
                        JSONObject a = assets.getJSONObject(i);
                        String name = a.optString("name", "");
                        if (name.equals("Chase.apk")) apkUrl = a.optString("browser_download_url", "");
                        if (name.equals("SHA256SUMS.txt")) sumsUrl = a.optString("browser_download_url", "");
                    }
                }
                String current = currentVersion(act);
                String latest = tag.startsWith("v") ? tag.substring(1) : tag;
                final String fApk = apkUrl, fSums = sumsUrl, fTag = tag;
                act.runOnUiThread(() -> {
                    if (fApk.isEmpty()) {
                        toast(act, "La release " + fTag + " no trae Chase.apk; no actualizo nada.");
                    } else if (compareVersions(latest, current) <= 0) {
                        toast(act, "Ya tienes la última versión (" + current + ").");
                    } else {
                        new AlertDialog.Builder(act)
                                .setTitle("Actualización disponible")
                                .setMessage("Chase " + latest + " está disponible (tienes " + current
                                        + "). Se descarga, se verifica por SHA-256 y Android te pedirá confirmar la instalación. Tus datos se conservan.")
                                .setPositiveButton("Descargar y aplicar", (d, w) ->
                                        download(act, io, fApk, fSums, latest))
                                .setNegativeButton("Ahora no", null)
                                .show();
                    }
                });
            } catch (Exception e) {
                act.runOnUiThread(() -> toast(act,
                        "No pude buscar actualizaciones: " + e.getMessage()));
            }
        });
    }

    private static void download(Activity act, ExecutorService io,
                                 String apkUrl, String sumsUrl, String version) {
        Toast.makeText(act, "Descargando Chase " + version + "…", Toast.LENGTH_LONG).show();
        io.execute(() -> {
            try {
                File dir = new File(act.getCacheDir(), "updates");
                if (!dir.exists() && !dir.mkdirs()) throw new Exception("sin carpeta de descarga");
                File apk = new File(dir, "Chase.apk");
                String sha = downloadTo(apkUrl, apk);
                if (!sumsUrl.isEmpty()) {
                    String expected = expectedSha(httpText(sumsUrl), "Chase.apk");
                    if (expected == null || !expected.equalsIgnoreCase(sha)) {
                        //noinspection ResultOfMethodCallIgnored
                        apk.delete();
                        throw new Exception("el SHA-256 no coincide con SHA256SUMS.txt; no instalo nada");
                    }
                }
                act.runOnUiThread(() -> install(act, apk));
            } catch (Exception e) {
                act.runOnUiThread(() -> toast(act,
                        "No pude aplicar la actualización: " + e.getMessage()));
            }
        });
    }

    private static void install(Activity act, File apk) {
        if (Build.VERSION.SDK_INT >= 26
                && !act.getPackageManager().canRequestPackageInstalls()) {
            toast(act, "Autoriza a Chase a instalar aplicaciones y toca el botón otra vez.");
            Intent s = new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                    Uri.parse("package:" + act.getPackageName()));
            act.startActivity(s);
            return;
        }
        Uri uri = Uri.parse("content://cloud.lucasmateo.chase.apkprovider/Chase.apk");
        Intent i = new Intent(Intent.ACTION_VIEW);
        i.setDataAndType(uri, "application/vnd.android.package-archive");
        i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION | Intent.FLAG_ACTIVITY_NEW_TASK);
        act.startActivity(i);
    }

    static String currentVersion(Activity act) {
        try {
            PackageInfo pi = act.getPackageManager().getPackageInfo(act.getPackageName(), 0);
            return pi.versionName == null ? "0" : pi.versionName;
        } catch (Exception e) {
            return "0";
        }
    }

    /** Compara versiones numéricas por puntos: >0 si a es mayor. */
    static int compareVersions(String a, String b) {
        String[] pa = a.split("\\."), pb = b.split("\\.");
        for (int i = 0; i < Math.max(pa.length, pb.length); i++) {
            int va = i < pa.length ? num(pa[i]) : 0;
            int vb = i < pb.length ? num(pb[i]) : 0;
            if (va != vb) return Integer.compare(va, vb);
        }
        return 0;
    }

    private static int num(String s) {
        int v = 0;
        for (char c : s.toCharArray()) {
            if (!Character.isDigit(c)) break;
            v = v * 10 + (c - '0');
        }
        return v;
    }

    static String expectedSha(String sums, String name) {
        for (String line : sums.split("\n")) {
            String[] f = line.trim().split("\\s+");
            if (f.length == 2 && f[1].replace("*", "").equals(name)
                    && f[0].length() == 64) return f[0];
        }
        return null;
    }

    private static String httpText(String url) throws Exception {
        HttpURLConnection c = open(url);
        try (BufferedReader r = new BufferedReader(
                new InputStreamReader(c.getInputStream(), StandardCharsets.UTF_8))) {
            StringBuilder sb = new StringBuilder();
            String line;
            while ((line = r.readLine()) != null) sb.append(line).append('\n');
            return sb.toString();
        } finally {
            c.disconnect();
        }
    }

    private static String downloadTo(String url, File dst) throws Exception {
        HttpURLConnection c = open(url);
        MessageDigest md = MessageDigest.getInstance("SHA-256");
        try (InputStream in = c.getInputStream();
             FileOutputStream out = new FileOutputStream(dst)) {
            byte[] buf = new byte[65536];
            int n;
            long total = 0;
            while ((n = in.read(buf)) > 0) {
                total += n;
                if (total > 300L * 1024 * 1024) throw new Exception("APK demasiado grande");
                md.update(buf, 0, n);
                out.write(buf, 0, n);
            }
        } finally {
            c.disconnect();
        }
        StringBuilder hex = new StringBuilder();
        for (byte b : md.digest()) hex.append(String.format("%02x", b));
        return hex.toString();
    }

    private static HttpURLConnection open(String url) throws Exception {
        HttpURLConnection c = (HttpURLConnection) new URL(url).openConnection();
        c.setConnectTimeout(20000);
        c.setReadTimeout(60000);
        c.setRequestProperty("Accept", "application/vnd.github+json");
        c.setRequestProperty("User-Agent", "Chase-APK");
        int code = c.getResponseCode();
        if (code < 200 || code >= 300) throw new Exception("HTTP " + code);
        return c;
    }

    private static void toast(Activity act, String msg) {
        Toast.makeText(act, msg, Toast.LENGTH_LONG).show();
    }
}
