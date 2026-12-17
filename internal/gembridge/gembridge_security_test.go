package gembridge

import "testing"

// C4: solo-lectura por verbos exactos, no subcadenas. Los nombres
// trampa de la auditoría ya no pasan; los de lectura reales sí, y
// una subcadena inocente dentro de otra palabra no bloquea.
func TestAllowedToolVerbosExactos(t *testing.T) {
	c := New(Config{URL: "http://127.0.0.1:1/mcp"})
	for _, name := range []string{
		"check_and_pay", "status_pagar", "listar_y_borrar",
		"search_and_transfer", "get_or_create", "listAndDelete",
		"files_write", "workflow_mission_delete", "mystery_tool",
		"publicar_estado", "read_and_publish",
	} {
		if c.AllowedTool(name) {
			t.Fatalf("%s no debe ser solo-lectura", name)
		}
	}
	for _, name := range []string{
		"workflow_queue_list", "files_read", "get_address",
		"search_settings", "listar_archivos", "health_check",
	} {
		if !c.AllowedTool(name) {
			t.Fatalf("%s sí es solo-lectura", name)
		}
	}
}
