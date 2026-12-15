package cloud.lucasmateo.chase;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.graphics.Color;
import android.os.Build;
import android.os.Bundle;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * Chase on Android, native: chat with the real Go agent embedded
 * in the APK. No commands to learn — "busca quién es…",
 * "recuérdame mañana a las 7…" and pasted links just work, exactly
 * like Telegram. Settings hold the 7API key / Telegram bot,
 * encrypted with the Android Keystore.
 */
public final class MainActivity extends Activity {
    private final ExecutorService io = Executors.newSingleThreadExecutor();
    private ChaseEngine engine;
    private TextView chat;
    private ScrollView scroll;
    private EditText input;
    private boolean serviceOn = false;

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        engine = new ChaseEngine(this);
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
                "Si aún no me conectas la API, toca Configurar.");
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

    private void showSettings() {
        LinearLayout form = new LinearLayout(this);
        form.setOrientation(LinearLayout.VERTICAL);
        int pad = dp(18);
        form.setPadding(pad, pad, pad, 0);
        // API/model of the owner's choice: 7API prefilled by
        // default; any other OpenAI-compatible API = type its
        // base URL + model name. No infinite provider list.
        EditText apiBase = field("URL base API (7API por defecto)",
                engine.plainOr("api_base", "https://7api.st/v1"), false);
        EditText modelCheap = field("Modelo diario",
                engine.plainOr("model_cheap", "deepseek-v4.1-flash"), false);
        EditText modelStrong = field("Modelo fuerte (opcional)",
                engine.getPlain("model_strong"), false);
        EditText apiKey = field("Clave API (7API u otra compatible)", engine.getSecret("api_key"), true);
        EditText fallbackModels = field("Modelos de respaldo misma API, separados por coma (opcional)",
                engine.getPlain("fallback_models"), false);
        EditText fallbackChain = field("Otras APIs de respaldo: https://api.ejemplo.com/v1|modelo|clave ; … (opcional)",
                engine.getSecret("fallback_chain"), true);
        fallbackChain.setSingleLine(false);
        fallbackChain.setMinLines(2);
        EditText geminiKey = field("Clave API de Google, tier gratis oficial (opcional, respaldo)", engine.getSecret("gemini_key"), true);
        EditText geminiModel = field("Modelo Google de respaldo", engine.plainOr("gemini_model", "gemini-3.1-flash-lite"), false);
        EditText tgToken = field("Token bot Telegram (BotFather, bot propio)", engine.getSecret("telegram_token"), true);
        EditText owner = field("Tu ID numérico de Telegram (dueño)", engine.getPlain("owner_id"), false);
        EditText searxng = field("SearXNG propio (opcional, https://…)", engine.getPlain("searxng_url"), false);
        EditText brave = field("Clave Brave Search (opcional)", engine.getSecret("brave_key"), true);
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
        TextView note = new TextView(this);
        note.setText("7API es el preset por defecto; la API de Google es solo una opción compatible de respaldo (tier gratis oficial, respeta sus límites). para otra API compatible con OpenAI cambia URL base, modelo y clave. Si la principal falla, Chase prueba solo los respaldos en orden. Las claves se guardan cifradas con el Keystore de Android. Sin clave respondo determinista y desde la memoria, 0 tokens.");
        form.addView(note);
        ScrollView sv = new ScrollView(this);
        sv.addView(form);
        new AlertDialog.Builder(this)
                .setTitle("Configurar Chase")
                .setView(sv)
                .setPositiveButton("Guardar", (d, w) -> {
                    try {
                        engine.putPlain("api_base", apiBase.getText().toString());
                        engine.putPlain("model_cheap", modelCheap.getText().toString());
                        engine.putPlain("model_strong", modelStrong.getText().toString());
                        engine.putPlain("fallback_models", fallbackModels.getText().toString());
                        engine.putSecret("fallback_chain", fallbackChain.getText().toString());
                        engine.putSecret("api_key", apiKey.getText().toString());
                        engine.putSecret("gemini_key", geminiKey.getText().toString());
                        engine.putPlain("gemini_model", geminiModel.getText().toString());
                        engine.putSecret("telegram_token", tgToken.getText().toString());
                        engine.putSecret("brave_key", brave.getText().toString());
                        engine.putPlain("owner_id", owner.getText().toString());
                        engine.putPlain("searxng_url", searxng.getText().toString());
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
        io.shutdownNow();
        super.onDestroy();
    }
}
