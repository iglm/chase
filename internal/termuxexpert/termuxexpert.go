// Package termuxexpert makes Chase a native Termux citizen in pure Go:
// no Ubuntu/proot on top, no root, no invented readings. Every function is
// pure and deterministic (0 tokens): detection from declared inputs,
// classification by the supported range, per-brand adapters, resource
// limits by RAM class, survival/installer plans, and the safety gate that
// must pass before any destructive action on a user's phone.
package termuxexpert

import (
	"fmt"
	"strings"
)

// Profile is what Chase could actually read about the phone. A zero field
// means "not read", never a guess: callers must declare it as unread.
type Profile struct {
	Brand        string // samsung, xiaomi, motorola, oppo, realme, vivo, pixel, generic
	AndroidMajor int    // e.g. 14; 0 = unread
	RAMGB        int    // physical RAM; 0 = unread
	StorageGB    int    // total storage; 0 = unread
	Arch         string // arm64, arm, x86_64
	Prefix       string // Termux $PREFIX, e.g. /data/data/com.termux/files/usr
	Home         string // Termux $HOME
	HasTermuxAPI bool   // termux-api commands present
	HasBoot      bool   // Termux:Boot installed
	AndroidGo    bool   // Android Go edition
}

// Mode is the honesty contract: what Chase may promise on this phone.
type Mode string

const (
	ModeFull    Mode = "completo" // audit + guided plan + offload + local tools
	ModeReduced Mode = "reducido" // audit + guide + offload only, no fluidity promise
	ModeGuide   Mode = "guia"     // unread/too old: guide and verify, promise nothing
)

// Classify applies the supported range decided for the unified plan:
// Android 11-15, >=3 GB RAM, >=32 GB storage for full mode. Android Go or
// 2 GB RAM drops to reduced. Unread fields drop to guide: never promise
// fluency on a phone Chase could not read.
func Classify(p Profile) (Mode, []string) {
	var reasons []string
	if p.AndroidMajor == 0 || p.RAMGB == 0 || p.StorageGB == 0 {
		return ModeGuide, []string{"perfil incompleto: campo no leido se declara, no se inventa"}
	}
	if p.AndroidMajor < 11 || p.AndroidMajor > 15 {
		reasons = append(reasons, fmt.Sprintf("Android %d fuera del rango soportado 11-15", p.AndroidMajor))
		return ModeGuide, reasons
	}
	if p.AndroidGo || p.RAMGB <= 2 {
		reasons = append(reasons, "Android Go o <=2 GB RAM: solo auditoria, guia y offload")
		return ModeReduced, reasons
	}
	if p.RAMGB < 3 || p.StorageGB < 32 {
		reasons = append(reasons, "bajo el minimo 3 GB RAM / 32 GB")
		return ModeReduced, reasons
	}
	return ModeFull, []string{"dentro del rango soportado"}
}

// Adapter is the per-brand layer over the common Android core: where the
// settings live and what usually bloats that brand. Unknown brand falls
// back to generic guided routes, declared as such.
type Adapter struct {
	Brand         string
	AutoStartPath string
	BatteryPath   string
	BloatNote     string
	Generic       bool
}

var adapters = map[string]Adapter{
	"samsung":  {Brand: "samsung", AutoStartPath: "Ajustes > Aplicaciones > [app] > Bateria", BatteryPath: "Ajustes > Cuidado del dispositivo > Bateria > Limites de uso en segundo plano", BloatNote: "apps Samsung duplicadas y tienda Galaxy; nunca tocar Knox ni servicios del sistema"},
	"xiaomi":   {Brand: "xiaomi", AutoStartPath: "Ajustes > Aplicaciones > Permisos > Inicio automatico", BatteryPath: "Ajustes > Bateria > [app] > Sin restricciones", BloatNote: "MIUI/HyperOS mata procesos agresivo: sin restricciones para Termux es obligatorio"},
	"motorola": {Brand: "motorola", AutoStartPath: "Ajustes > Aplicaciones > [app] > Bateria > Sin restricciones", BatteryPath: "Ajustes > Bateria > Uso de bateria", BloatNote: "capa limpia: poco bloat, foco en almacenamiento y duplicados"},
	"oppo":     {Brand: "oppo", AutoStartPath: "Ajustes > Aplicaciones > Inicio automatico", BatteryPath: "Ajustes > Bateria > Mas ajustes > Optimizacion de bateria", BloatNote: "ColorOS: RAM virtual y HeyTap; caso guia Reno7"},
	"realme":   {Brand: "realme", AutoStartPath: "Ajustes > Aplicaciones > Inicio automatico", BatteryPath: "Ajustes > Bateria > Optimizacion de bateria", BloatNote: "realme UI hereda ColorOS: mismos cuidados que OPPO"},
	"vivo":     {Brand: "vivo", AutoStartPath: "Ajustes > Aplicaciones > Inicio automatico", BatteryPath: "Ajustes > Bateria > Alto consumo en segundo plano", BloatNote: "Funtouch/OriginOS: permitir alto consumo solo a Termux y mensajeria critica"},
	"pixel":    {Brand: "pixel", AutoStartPath: "Ajustes > Aplicaciones > [app] > Bateria > Sin restricciones", BatteryPath: "Ajustes > Bateria > Uso de bateria", BloatNote: "Android puro: referencia del nucleo comun, sin adaptador especial"},
}

// AdapterFor returns the brand adapter or the declared generic fallback.
func AdapterFor(brand string) Adapter {
	if a, ok := adapters[strings.ToLower(strings.TrimSpace(brand))]; ok {
		return a
	}
	return Adapter{
		Brand:         "generic",
		AutoStartPath: "Ajustes > Aplicaciones > [app] (ruta guiada, varia por marca)",
		BatteryPath:   "Ajustes > Bateria > [app] > Sin restricciones (ruta guiada)",
		BloatNote:     "marca sin adaptador: solo nucleo comun, nada especifico se promete",
		Generic:       true,
	}
}

// Limits are the resource ceilings Chase sets for itself on the phone so
// it never becomes the reason the phone feels slow. Wasm plasmid caps by
// class scale with RAM; the 6 GB row is the Reno7-proven contract.
type Limits struct {
	GoMemLimitMiB int
	GoGC          int
	WasmCalcMiB   int
	WasmParserMiB int
	WasmOCRMiB    int
}

func LimitsFor(ramGB int) Limits {
	switch {
	case ramGB <= 2:
		return Limits{GoMemLimitMiB: 192, GoGC: 50, WasmCalcMiB: 8, WasmParserMiB: 48, WasmOCRMiB: 0} // OCR offloaded
	case ramGB <= 4:
		return Limits{GoMemLimitMiB: 320, GoGC: 50, WasmCalcMiB: 16, WasmParserMiB: 96, WasmOCRMiB: 128}
	case ramGB <= 6:
		return Limits{GoMemLimitMiB: 512, GoGC: 50, WasmCalcMiB: 16, WasmParserMiB: 128, WasmOCRMiB: 192}
	default:
		return Limits{GoMemLimitMiB: 768, GoGC: 75, WasmCalcMiB: 32, WasmParserMiB: 256, WasmOCRMiB: 256}
	}
}

// Env renders the limits as the environment Chase exports for itself.
func (l Limits) Env() []string {
	return []string{
		fmt.Sprintf("GOMEMLIMIT=%dMiB", l.GoMemLimitMiB),
		fmt.Sprintf("GOGC=%d", l.GoGC),
		fmt.Sprintf("CHASE_WASM_CALC_MIB=%d", l.WasmCalcMiB),
		fmt.Sprintf("CHASE_WASM_PARSER_MIB=%d", l.WasmParserMiB),
		fmt.Sprintf("CHASE_WASM_OCR_MIB=%d", l.WasmOCRMiB),
	}
}

// SurvivalPlan is how Chase stays alive in Termux without Ubuntu/proot:
// wake-lock, battery exemption guided per brand, boot start, and a queue
// that resumes after Android kills the process, declaring where it stopped.
func SurvivalPlan(p Profile) []string {
	a := AdapterFor(p.Brand)
	steps := []string{
		"binario Go nativo arm64 en $PREFIX/bin, sin proot ni distro invitada",
		"termux-wake-lock al arrancar; soltarlo al cerrar limpio",
		"bateria sin restricciones para Termux, guiado: " + a.BatteryPath,
		"inicio automatico permitido solo a Termux: " + a.AutoStartPath,
		"cola offline idempotente por hash con estado final y plazo: si Android mata el proceso, al volver declara donde quedo, nunca bucle silencioso",
		"trabajo pesado por trozos con los limites de LimitsFor: el celular captura y muestra, Chase procesa fuera lo grande",
	}
	if p.HasBoot {
		steps = append(steps, "Termux:Boot presente: script de arranque con wake-lock y latido en log")
	} else {
		steps = append(steps, "sin Termux:Boot: arranque manual declarado, no se finge persistencia")
	}
	if !p.HasTermuxAPI {
		steps = append(steps, "sin Termux:API: sin bateria/notificaciones leidas, se declara no leido")
	}
	return steps
}

// InstallerPlan is the one-command install contract. It refuses to plan
// an unverifiable install: no SHA-256, no plan.
func InstallerPlan(version, sha256 string, p Profile) ([]string, error) {
	if strings.TrimSpace(sha256) == "" {
		return nil, fmt.Errorf("sin SHA-256 no hay instalacion: verificacion obligatoria")
	}
	if p.Arch != "" && p.Arch != "arm64" {
		return nil, fmt.Errorf("arquitectura %s no soportada por el binario arm64: declarado, no forzado", p.Arch)
	}
	return []string{
		"descargar Chase " + version + " arm64 a archivo temporal en $PREFIX/tmp",
		"verificar SHA-256 " + sha256 + "; si no coincide, abortar sin tocar el binario actual",
		"guardar binario anterior como chase.anterior para reversa en un comando",
		"renombrar atomico a $PREFIX/bin/chase y dejar PATH listo",
		"primer exito sin clave en menos de un minuto: auditoria de almacenamiento solo lectura",
		"si algo falla: mensaje en lenguaje simple con salida, nunca error crudo",
	}, nil
}

// Action is anything Chase might do to the phone. The gate is the layer
// zero decided for the unified plan: photo of the before, preview,
// hash-bound confirmation, trash with manifest, undo. Cache is fine;
// bank/2FA data never, without verified backup.
type Action struct {
	Kind             string // cache, duplicado, bloat, datos, ajuste
	PreviewShown     bool
	ConfirmHash      string
	UndoReady        bool
	BackupVerified   bool
	TouchesBankOr2FA bool
}

func SafetyGate(a Action) (bool, string) {
	if a.TouchesBankOr2FA && !a.BackupVerified {
		return false, "toca banco/2FA sin respaldo verificado: bloqueado"
	}
	if a.Kind == "datos" && !a.BackupVerified {
		return false, "borrar datos (no cache) sin respaldo verificado: bloqueado"
	}
	if !a.PreviewShown {
		return false, "sin vista previa de que se toca: bloqueado"
	}
	if strings.TrimSpace(a.ConfirmHash) == "" {
		return false, "confirmacion no ligada a hash del plan: bloqueado"
	}
	if !a.UndoReady {
		return false, "sin deshacer listo (foto del antes + papelera con manifiesto): bloqueado"
	}
	return true, "puerta de seguridad verde: vista previa, hash, reversa"
}

// SkillFromFailure turns a real failure on a phone model into a Markdown
// skill proposal, Hermes-style with Chase brakes: origin case cited, a
// known-values test, and approval required. It never auto-applies.
func SkillFromFailure(model, failure, fix, test string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Skill propuesta: %s\n\n", model)
	fmt.Fprintf(&b, "- Caso que la origino: %s\n", failure)
	fmt.Fprintf(&b, "- Arreglo: %s\n", fix)
	fmt.Fprintf(&b, "- Prueba de valores conocidos: %s\n", test)
	b.WriteString("- Puerta: corre contra la suite dorada de regresion; si no pasa, cuarentena declarada.\n")
	b.WriteString("- Activacion: solo con aprobacion de Lucas Mateo Tabares. Nunca auto-aplicar: aflojar seguridad, tocar secretos, subirse el presupuesto, modificar el verificador.\n")
	return b.String()
}

// Brands lists adapter coverage in the Colombia-first order decided for
// the plan, so docs and UI never promise a brand without an adapter.
func Brands() []string {
	order := []string{"samsung", "xiaomi", "motorola", "oppo", "realme", "vivo", "pixel"}
	return order
}
