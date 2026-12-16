package cloud.lucasmateo.chase;

import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.view.MotionEvent;
import android.view.ScaleGestureDetector;
import android.view.View;

import org.json.JSONArray;
import org.json.JSONObject;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * Chase's own knowledge-graph view: notes, tags and missing links
 * as nodes, drawn on a native Canvas with a simple force layout.
 * Original code — no Obsidian code/assets/branding; linked-note
 * graphs are a generic idea. Data comes from the Go core
 * (-graph-json), local, 0 tokens. Tap a node for its neighbors.
 */
public final class GraphView extends View {
    public interface Listener { void onNode(String info); }

    static final class Node {
        String id, label, kind, path;
        int degree; boolean orphan;
        float x, y, vx, vy;
    }

    private final List<Node> nodes = new ArrayList<>();
    private final List<String[]> edges = new ArrayList<>();
    private final Map<String, Node> byId = new HashMap<>();
    private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final ScaleGestureDetector scaler;
    private float scale = 1f, ox = 0f, oy = 0f, lastX, lastY;
    private Node selected, dragging;
    private Listener listener;
    private String stats = "";

    public GraphView(Context ctx) {
        super(ctx);
        setBackgroundColor(Color.parseColor("#0D130F"));
        scaler = new ScaleGestureDetector(ctx, new ScaleGestureDetector.SimpleOnScaleGestureListener() {
            @Override public boolean onScale(ScaleGestureDetector d) {
                scale = Math.max(0.25f, Math.min(4f, scale * d.getScaleFactor()));
                invalidate();
                return true;
            }
        });
    }

    public void setListener(Listener l) { listener = l; }
    public String stats() { return stats; }

    public void load(String json) throws Exception {
        JSONObject root = new JSONObject(json);
        JSONArray ns = root.getJSONArray("nodes");
        JSONArray es = root.getJSONArray("edges");
        nodes.clear(); edges.clear(); byId.clear();
        for (int i = 0; i < ns.length(); i++) {
            JSONObject o = ns.getJSONObject(i);
            Node n = new Node();
            n.id = o.getString("id"); n.label = o.getString("label");
            n.kind = o.optString("kind", "nota"); n.path = o.optString("path", "");
            n.degree = o.optInt("degree", 0); n.orphan = o.optBoolean("orphan", false);
            double a = i * 2.399963, r = 40 + 22 * Math.sqrt(i);
            n.x = (float) (500 + r * Math.cos(a)); n.y = (float) (500 + r * Math.sin(a));
            nodes.add(n); byId.put(n.id, n);
        }
        for (int i = 0; i < es.length(); i++) {
            JSONObject o = es.getJSONObject(i);
            edges.add(new String[]{o.getString("from"), o.getString("to")});
        }
        JSONObject st = root.getJSONObject("stats");
        stats = st.optInt("notes") + " notas · " + st.optInt("tags") + " etiquetas · "
                + st.optInt("missing") + " faltantes · " + st.optInt("edges")
                + " conexiones · " + st.optInt("orphans") + " huérfanas";
        layout();
        invalidate();
    }

    private void layout() {
        for (int it = 0; it < 140; it++) {
            for (Node a : nodes) {
                a.vx *= 0.82f; a.vy *= 0.82f;
                for (Node b : nodes) {
                    if (a == b) continue;
                    float dx = a.x - b.x, dy = a.y - b.y, d2 = dx * dx + dy * dy + 40;
                    a.vx += dx / d2 * 260; a.vy += dy / d2 * 260;
                }
                a.vx += (500 - a.x) * 0.002f; a.vy += (500 - a.y) * 0.002f;
            }
            for (String[] e : edges) {
                Node a = byId.get(e[0]), b = byId.get(e[1]);
                if (a == null || b == null) continue;
                float dx = b.x - a.x, dy = b.y - a.y;
                float d = (float) Math.max(1, Math.hypot(dx, dy)), f = (d - 110) * 0.012f;
                a.vx += dx / d * f; a.vy += dy / d * f;
                b.vx -= dx / d * f; b.vy -= dy / d * f;
            }
            for (Node a : nodes) { a.x += a.vx; a.y += a.vy; }
        }
    }

    @Override protected void onDraw(Canvas c) {
        super.onDraw(c);
        c.save();
        c.translate(getWidth() / 2f + ox, getHeight() / 2f + oy);
        c.scale(scale, scale);
        c.translate(-500, -500);
        paint.setStrokeWidth(1.5f / scale);
        paint.setColor(Color.argb(90, 126, 224, 143));
        for (String[] e : edges) {
            Node a = byId.get(e[0]), b = byId.get(e[1]);
            if (a != null && b != null) c.drawLine(a.x, a.y, b.x, b.y, paint);
        }
        paint.setTextSize(30f / scale + 8);
        for (Node n : nodes) {
            float r = 10 + Math.min(26, n.degree * 3);
            paint.setStyle(Paint.Style.FILL);
            paint.setColor(n == selected ? Color.parseColor("#FFD54F")
                    : "etiqueta".equals(n.kind) ? Color.parseColor("#64B5F6")
                    : "faltante".equals(n.kind) ? Color.parseColor("#E57373")
                    : n.orphan ? Color.GRAY : Color.parseColor("#57B96E"));
            c.drawCircle(n.x, n.y, r, paint);
            paint.setColor(Color.parseColor("#EEF3EE"));
            String label = n.label.length() > 30 ? n.label.substring(0, 30) : n.label;
            c.drawText(label, n.x + r + 4, n.y + 8, paint);
        }
        c.restore();
    }

    private Node nodeAt(float sx, float sy) {
        float x = (sx - getWidth() / 2f - ox) / scale + 500;
        float y = (sy - getHeight() / 2f - oy) / scale + 500;
        Node best = null; double bd = 1e9;
        for (Node n : nodes) {
            double d = Math.hypot(n.x - x, n.y - y);
            if (d < bd) { bd = d; best = n; }
        }
        return bd < 55 ? best : null;
    }

    @Override public boolean onTouchEvent(MotionEvent ev) {
        scaler.onTouchEvent(ev);
        switch (ev.getActionMasked()) {
            case MotionEvent.ACTION_DOWN:
                lastX = ev.getX(); lastY = ev.getY();
                dragging = nodeAt(ev.getX(), ev.getY());
                if (dragging != null) { selected = dragging; report(selected); }
                invalidate();
                return true;
            case MotionEvent.ACTION_MOVE:
                if (dragging != null) {
                    dragging.x += (ev.getX() - lastX) / scale;
                    dragging.y += (ev.getY() - lastY) / scale;
                } else if (ev.getPointerCount() == 1) {
                    ox += ev.getX() - lastX; oy += ev.getY() - lastY;
                }
                lastX = ev.getX(); lastY = ev.getY();
                invalidate();
                return true;
            case MotionEvent.ACTION_UP:
            case MotionEvent.ACTION_CANCEL:
                dragging = null;
                return true;
            default:
                return true;
        }
    }

    private void report(Node n) {
        if (listener == null) return;
        List<String> vec = new ArrayList<>();
        for (String[] e : edges) {
            if (e[0].equals(n.id) && byId.get(e[1]) != null) vec.add(byId.get(e[1]).label);
            if (e[1].equals(n.id) && byId.get(e[0]) != null) vec.add(byId.get(e[0]).label);
        }
        listener.onNode(n.label + " (" + n.kind + ")"
                + (n.path.isEmpty() ? "" : "\n" + n.path)
                + "\n" + n.degree + " conexiones"
                + (vec.isEmpty() ? "\nHuérfana: sin conexiones todavía."
                        : "\nVecinos: " + String.join(", ", vec)));
    }
}
