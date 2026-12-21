package cloud.lucasmateo.chase;

/**
 * Reglas puras de la importación APK &lt;- Termux (sin Android, para
 * probarlas en JVM pelada). Caso exacto de Lucas, 2026-12-21 en su
 * Reno7 con la 0.42: Gemini configurada en Termux, panel doctor todo
 * verde tras conceder RUN_COMMAND desde el botón del panel, y el chat
 * seguía degradado sin modelo. La causa: el callback de permisos
 * ignoraba el código 7 (RUN_COMMAND) y la importación que corrió al
 * abrir fue antes de conceder el permiso, así que falló en silencio
 * y nadie la re-disparó ni reinició el binario embebido.
 */
final class ImportTermuxLogic {
    private ImportTermuxLogic() {}

    /** Al abrir: con permiso ya concedido y sin config propia se
     *  importa sola en cada apertura (no solo la primera). */
    static boolean importarAlAbrir(boolean termuxInstalado, boolean permiso,
                                   boolean configPropia) {
        return termuxInstalado && permiso && !configPropia;
    }

    /** Al abrir sin permiso: se pide solo si hay Termux y falta config. */
    static boolean pedirPermisoAlAbrir(boolean termuxInstalado, boolean permiso,
                                       boolean configPropia) {
        return termuxInstalado && !permiso && !configPropia;
    }

    /** Tras conceder RUN_COMMAND (al abrir o desde el panel) se
     *  importa y se reinicia el binario: conceder no puede quedar
     *  en un semáforo verde con el chat degradado de antes. */
    static boolean importarTrasConceder(boolean concedido, boolean configPropia) {
        return concedido && !configPropia;
    }

    /** Al volver a la app (permiso concedido en Ajustes del sistema)
     *  se reintenta una vez si sigue sin config propia. */
    static boolean importarAlVolver(boolean termuxInstalado, boolean permiso,
                                    boolean configPropia, boolean yaReintentado) {
        return termuxInstalado && permiso && !configPropia && !yaReintentado;
    }

    /** Gemini importada sin proveedor declarado (p. ej. guardada como
     *  respaldo en Termux) manda como proveedor google: si la APK
     *  dejara el proveedor por defecto openrouter sin clave, el
     *  binario descartaría Gemini y seguiría degradado. */
    static String proveedorImportado(String declarado, boolean hayGemini,
                                     boolean hayOtraClave) {
        String p = declarado == null ? "" : declarado.trim();
        if (!p.isEmpty()) return p;
        if (hayGemini && !hayOtraClave) return "google";
        return "";
    }

    /** Rescate en el builder: clave Gemini presente, sin clave del
     *  proveedor por defecto y proveedor vacío/openrouter guardado
     *  sin clave (pantalla de ajustes) => Gemini es la principal. */
    static boolean geminiManda(String proveedor, boolean hayGemini,
                               boolean hayClaveProveedor) {
        String p = proveedor == null ? "" : proveedor.trim();
        return hayGemini && !hayClaveProveedor
                && (p.isEmpty() || "openrouter".equals(p));
    }
}
