package nucleo

// Idea 67: sandbox de skills con firma verificable (Ed25519, stdlib).
// No ejecuta nada: decide si una skill puede correr y con qué límites.
// La clave de firma es del autor; aquí no hay claves reales.

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var PermisosSkill = map[string]bool{
	"leer-notas": true, "escribir-notas": true, "leer-archivos": true,
	"red": true, "enviar-mensajes": true, "gastar": true, "borrar": true,
	"ejecutar": true,
}

// RiesgoAlto exige palabra del dueño por pieza, nunca concesión silenciosa.
var RiesgoAlto = map[string]bool{"gastar": true, "borrar": true, "ejecutar": true, "enviar-mensajes": true}

type Skill struct {
	Nombre    string   `json:"nombre"`
	Version   string   `json:"version"`
	Autor     string   `json:"autor"`
	Permisos  []string `json:"permisos"`
	SHA256    string   `json:"sha256"` // del payload
	FirmaHex  string   `json:"firma"`  // Ed25519 sobre MensajeCanonico
	ClavePub  string   `json:"clave_publica"`
	Limites   Limites  `json:"limites"`
}

type Limites struct {
	SegundosCPU int `json:"segundos_cpu"`
	MemoriaMB   int `json:"memoria_mb"`
	BytesRed    int `json:"bytes_red"` // 0 = sin red aunque declare permiso
}

func (s Skill) MensajeCanonico() []byte {
	perms := append([]string(nil), s.Permisos...)
	sort.Strings(perms)
	return []byte(strings.Join([]string{
		"chase-skill-v1", s.Nombre, s.Version, s.Autor,
		strings.ToLower(s.SHA256), strings.Join(perms, ","),
		fmt.Sprintf("%d/%d/%d", s.Limites.SegundosCPU, s.Limites.MemoriaMB, s.Limites.BytesRed),
	}, "\n"))
}

// FirmarSkill lo usa el autor con su clave (en pruebas, clave efímera).
func FirmarSkill(s *Skill, priv ed25519.PrivateKey) {
	s.ClavePub = hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	s.FirmaHex = hex.EncodeToString(ed25519.Sign(priv, s.MensajeCanonico()))
}

func HuellaPayload(payload []byte) string {
	h := sha256.Sum256(payload)
	return hex.EncodeToString(h[:])
}

// VerificarSkill: firma válida + huella del payload + permisos conocidos
// + límites sanos. Devuelve todos los problemas, no solo el primero.
func VerificarSkill(s Skill, payload []byte) []string {
	var errs []string
	if s.Nombre == "" || s.Autor == "" {
		errs = append(errs, "sin nombre o autor")
	}
	if HuellaPayload(payload) != strings.ToLower(s.SHA256) {
		errs = append(errs, "sha256 no coincide con el payload")
	}
	pub, err := hex.DecodeString(s.ClavePub)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		errs = append(errs, "clave pública inválida")
	} else {
		firma, err := hex.DecodeString(s.FirmaHex)
		if err != nil || !ed25519.Verify(ed25519.PublicKey(pub), s.MensajeCanonico(), firma) {
			errs = append(errs, "firma no verificable")
		}
	}
	for _, p := range s.Permisos {
		if !PermisosSkill[p] {
			errs = append(errs, "permiso desconocido: "+p)
		}
	}
	if s.Limites.SegundosCPU <= 0 || s.Limites.SegundosCPU > 300 ||
		s.Limites.MemoriaMB <= 0 || s.Limites.MemoriaMB > 2048 || s.Limites.BytesRed < 0 {
		errs = append(errs, "límites fuera de rango")
	}
	return errs
}

// Concesion: lo que el dueño otorgó de verdad, con vencimiento.
type Concesion struct {
	Permisos map[string]bool
	Vence    time.Time
	// AltoRiesgoConfirmado: permisos de riesgo alto confirmados por pieza.
	AltoRiesgoConfirmado map[string]bool
}

func (c Concesion) Puede(s Skill, permiso string, ahora time.Time) error {
	declarado := false
	for _, p := range s.Permisos {
		if p == permiso {
			declarado = true
		}
	}
	if !declarado {
		return errors.New("la skill no declaró el permiso " + permiso)
	}
	if !c.Vence.IsZero() && ahora.After(c.Vence) {
		return errors.New("concesión vencida")
	}
	if !c.Permisos[permiso] {
		return errors.New("permiso no concedido: " + permiso)
	}
	if RiesgoAlto[permiso] && !c.AltoRiesgoConfirmado[permiso] {
		return errors.New("riesgo alto sin confirmación por pieza: " + permiso)
	}
	if permiso == "red" && s.Limites.BytesRed == 0 {
		return errors.New("red declarada pero límite de bytes en 0")
	}
	return nil
}

// ResolverDentro impide salir del directorio de la skill (../, absolutos).
func ResolverDentro(base, rel string) (string, error) {
	if rel == "" || filepath.IsAbs(rel) {
		return "", errors.New("ruta inválida")
	}
	limpia := filepath.Clean(rel)
	if limpia == ".." || strings.HasPrefix(limpia, ".."+string(filepath.Separator)) {
		return "", errors.New("ruta fuera del sandbox: " + rel)
	}
	return filepath.Join(base, limpia), nil
}
