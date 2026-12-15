package cloud.lucasmateo.chase;

import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Canvas;
import android.graphics.ColorMatrix;
import android.graphics.ColorMatrixColorFilter;
import android.graphics.Matrix;
import android.graphics.Paint;
import android.media.ExifInterface;
import android.net.Uri;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;

/**
 * Native on-device OCR for photos (receipts, labels, notebook
 * pages), designed so it cannot inflate tokens:
 *
 *  - The image is decoded downscaled (max 2048 px on the long
 *    side), EXIF-rotated and grayscaled locally; it never leaves
 *    the phone and is never sent to a vision model by default.
 *  - Recognition is Tesseract 5 (via Tesseract4Android, Apache
 *    2.0, Spanish traineddata) IF its single AAR is bundled in
 *    the APK (android/vendor/, see docs/voz-ocr-android.md).
 *    Android's framework has no general OCR API, and this build
 *    system is deliberately dependency-free (javac + d8, no
 *    Gradle), so the engine is loaded by reflection when present
 *    and its absence is declared honestly instead of faking OCR.
 *    ML Kit was evaluated and rejected for this build system:
 *    its bundled variant pulls 67 transitive artifacts with
 *    resources/manifest merging, which needs Gradle (documented
 *    in docs/voz-ocr-android.md as the alternative if the build
 *    ever migrates).
 *  - The extracted text is shown to the owner for confirmation,
 *    with Tesseract's mean confidence when available; default
 *    actions are free (save as note / copy). Asking the model
 *    about it is an explicit choice (OcrText).
 *
 * Honest limits: Tesseract reads printed Spanish well on sharp,
 * straight photos and poorly on handwriting, blur, glare or
 * skewed receipts; it is slower than ML Kit (seconds, not
 * milliseconds) and adds ~10 MB to the APK (arm64 native libs
 * ~7.5 MB + spa.traineddata ~2.3 MB from tessdata_fast).
 * Nothing is downloaded at runtime.
 */
public final class NativeOcr {
    public interface Callback {
        /** confidence: Tesseract mean confidence 0-100, -1 unknown. */
        void onText(OcrText.Cleaned cleaned, int confidence);
        void onError(String plainMessage);
    }

    /** Long-side cap: enough for OCR, bounded memory on any phone. */
    static final int MAX_SIDE_PX = 2048;

    private NativeOcr() {}

    /** True when the Tesseract engine is bundled in this APK. */
    public static boolean engineBundled() {
        try {
            Class.forName("com.googlecode.tesseract.android.TessBaseAPI");
            return true;
        } catch (Throwable t) {
            return false;
        }
    }

    public static String engineLabel() {
        return engineBundled()
                ? "OCR en el teléfono (Tesseract, sin internet ni tokens)"
                : "sin motor OCR en esta compilación";
    }

    /**
     * Recognize text from an image Uri. Blocking decode + OCR;
     * call off the UI thread. The callback fires on that thread.
     */
    public static void recognize(Context ctx, Uri uri, Callback cb) {
        if (!engineBundled()) {
            cb.onError("Esta compilación de Chase no trae motor OCR, así que no puedo leer la foto todavía. "
                    + "No la envié a ningún lado: la foto se quedó en tu teléfono. "
                    + "El OCR nativo llega empaquetado en la próxima versión estable (Tesseract en el teléfono, sin tokens); "
                    + "mientras tanto puedes copiar el texto y pegármelo, o dictármelo con el botón Hablar.");
            return;
        }
        Bitmap bitmap;
        try {
            bitmap = decodeDownscaled(ctx, uri);
        } catch (Exception e) {
            cb.onError("No pude abrir esa imagen. Prueba con otra foto (JPG o PNG).");
            return;
        }
        if (bitmap == null) {
            cb.onError("No pude abrir esa imagen. Prueba con otra foto (JPG o PNG).");
            return;
        }
        try {
            recognizeWithTesseract(ctx, bitmap, cb);
        } catch (Throwable t) {
            cb.onError("El OCR falló esta vez. Prueba con una foto más nítida y derecha.");
        }
    }

    static Bitmap decodeDownscaled(Context ctx, Uri uri) throws Exception {
        BitmapFactory.Options bounds = new BitmapFactory.Options();
        bounds.inJustDecodeBounds = true;
        try (InputStream in = ctx.getContentResolver().openInputStream(uri)) {
            if (in == null) return null;
            BitmapFactory.decodeStream(in, null, bounds);
        }
        if (bounds.outWidth <= 0 || bounds.outHeight <= 0) return null;
        int sample = 1;
        int longest = Math.max(bounds.outWidth, bounds.outHeight);
        while (longest / (sample * 2) >= MAX_SIDE_PX) sample *= 2;
        BitmapFactory.Options opts = new BitmapFactory.Options();
        opts.inSampleSize = sample;
        Bitmap bitmap;
        try (InputStream in = ctx.getContentResolver().openInputStream(uri)) {
            if (in == null) return null;
            bitmap = BitmapFactory.decodeStream(in, null, opts);
        }
        if (bitmap == null) return null;
        int rotation = exifRotation(ctx, uri);
        if (rotation != 0) {
            Matrix m = new Matrix();
            m.postRotate(rotation);
            Bitmap rotated = Bitmap.createBitmap(
                    bitmap, 0, 0, bitmap.getWidth(), bitmap.getHeight(), m, true);
            if (rotated != bitmap) bitmap.recycle();
            bitmap = rotated;
        }
        return bitmap;
    }

    private static int exifRotation(Context ctx, Uri uri) {
        try (InputStream in = ctx.getContentResolver().openInputStream(uri)) {
            if (in == null) return 0;
            ExifInterface exif = new ExifInterface(in);
            int orientation = exif.getAttributeInt(
                    ExifInterface.TAG_ORIENTATION, ExifInterface.ORIENTATION_NORMAL);
            switch (orientation) {
                case ExifInterface.ORIENTATION_ROTATE_90: return 90;
                case ExifInterface.ORIENTATION_ROTATE_180: return 180;
                case ExifInterface.ORIENTATION_ROTATE_270: return 270;
                default: return 0;
            }
        } catch (Exception e) {
            return 0;
        }
    }

    // Tesseract by reflection: compile-time dependency-free,
    // runtime optional. API used (Tesseract4Android 4.9.0,
    // verified against the AAR): new TessBaseAPI(),
    // init(dataPath, "spa"), setPageSegMode(3=PSM_AUTO),
    // setImage(Bitmap), getUTF8Text(), meanConfidence(),
    // recycle(). dataPath must contain tessdata/spa.traineddata,
    // copied once from APK assets to private storage.
    private static void recognizeWithTesseract(Context ctx, Bitmap bitmap, Callback cb)
            throws Exception {
        File dataDir = ensureTessdata(ctx);
        if (dataDir == null) {
            cb.onError("Falta el modelo de español del OCR (spa.traineddata) en esta compilación. "
                    + "La foto no salió de tu teléfono.");
            return;
        }
        Class<?> apiClass = Class.forName("com.googlecode.tesseract.android.TessBaseAPI");
        Object api = apiClass.getDeclaredConstructor().newInstance();
        try {
            Object ok = apiClass.getMethod("init", String.class, String.class)
                    .invoke(api, dataDir.getAbsolutePath(), "spa");
            if (!Boolean.TRUE.equals(ok)) {
                cb.onError("El OCR no pudo iniciar su motor de español. La foto no salió de tu teléfono.");
                return;
            }
            try {
                apiClass.getMethod("setPageSegMode", int.class).invoke(api, 3);
            } catch (Throwable ignored) {
                // Default segmentation is fine.
            }
            apiClass.getMethod("setImage", Bitmap.class).invoke(api, toGrayscale(bitmap));
            Object text = apiClass.getMethod("getUTF8Text").invoke(api);
            int confidence = -1;
            try {
                Object c = apiClass.getMethod("meanConfidence").invoke(api);
                if (c instanceof Integer) confidence = (Integer) c;
            } catch (Throwable ignored) {
            }
            OcrText.Cleaned cleaned = OcrText.clean(text == null ? "" : text.toString());
            if (cleaned.text.isEmpty()) {
                cb.onError("No encontré texto legible en la foto. Prueba más cerca, con luz y derecha.");
            } else {
                cb.onText(cleaned, confidence);
            }
        } finally {
            closeQuietly(api);
        }
    }

    /** Copy assets/tessdata/spa.traineddata to private storage once. */
    private static File ensureTessdata(Context ctx) {
        try {
            File dir = new File(ctx.getFilesDir(), "ocr");
            File tessdata = new File(dir, "tessdata");
            File model = new File(tessdata, "spa.traineddata");
            if (model.isFile() && model.length() > 100_000) return dir;
            if (!tessdata.mkdirs() && !tessdata.isDirectory()) return null;
            try (InputStream in = ctx.getAssets().open("tessdata/spa.traineddata");
                 OutputStream out = new FileOutputStream(model)) {
                byte[] buf = new byte[65536];
                int n;
                while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
            }
            return model.length() > 100_000 ? dir : null;
        } catch (Exception e) {
            return null;
        }
    }

    /** Grayscale ARGB copy: Tesseract's JNI needs a software bitmap. */
    static Bitmap toGrayscale(Bitmap src) {
        Bitmap out = Bitmap.createBitmap(
                src.getWidth(), src.getHeight(), Bitmap.Config.ARGB_8888);
        Canvas canvas = new Canvas(out);
        Paint paint = new Paint();
        ColorMatrix matrix = new ColorMatrix();
        matrix.setSaturation(0f);
        paint.setColorFilter(new ColorMatrixColorFilter(matrix));
        canvas.drawBitmap(src, 0, 0, paint);
        return out;
    }

    private static void closeQuietly(Object api) {
        try {
            api.getClass().getMethod("recycle").invoke(api);
        } catch (Throwable ignored) {
        }
    }
}
