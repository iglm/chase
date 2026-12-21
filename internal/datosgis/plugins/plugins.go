// Package plugins: plugins Wasm firmados y revocables.
// Manifiesto (nombre, versión, hash, permisos, exportaciones), firma ed25519,
// lista de revocación y análisis del módulo Wasm (magia, secciones,
// importaciones/exportaciones) sin ejecutarlo: la ejecución es del anfitrión
// Wasm (wazero) fuera de este paquete, y solo tras verificar firma+permisos+
// no revocación. Un plugin sin verificar no corre: error declarado.
package plugins

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type Manifiesto struct {
	Nombre   string
	Version  string
	SHA256   string
	Permisos []string // p. ej. "leer:corpus", "red:ninguna", "escribir:borradores"
	Exporta  []string
	Firma    []byte
}

func mensaje(m Manifiesto) []byte {
	permisos := append([]string(nil), m.Permisos...)
	sort.Strings(permisos)
	return []byte(m.Nombre + "|" + m.Version + "|" + m.SHA256 + "|" + strings.Join(permisos, ","))
}

func Firmar(m Manifiesto, clave ed25519.PrivateKey) Manifiesto {
	m.Firma = ed25519.Sign(clave, mensaje(m))
	return m
}

type Revocaciones struct{ Entradas map[string]string } // "nombre@version" o hash -> motivo

func (r *Revocaciones) Revocar(clave, motivo string) {
	if r.Entradas == nil {
		r.Entradas = map[string]string{}
	}
	r.Entradas[clave] = motivo
}
func (r *Revocaciones) Motivo(m Manifiesto) (string, bool) {
	if r == nil {
		return "", false
	}
	if motivo, ok := r.Entradas[m.Nombre+"@"+m.Version]; ok {
		return motivo, true
	}
	motivo, ok := r.Entradas[m.SHA256]
	return motivo, ok
}

var ErrNoAutorizado = errors.New("plugin no autorizado")

// Verificar: hash del módulo, firma, revocación y permisos dentro de lo concedido.
func Verificar(m Manifiesto, modulo []byte, publica ed25519.PublicKey, rev *Revocaciones, concedidos []string) error {
	if motivo, ok := rev.Motivo(m); ok {
		return fmt.Errorf("%w: revocado (%s)", ErrNoAutorizado, motivo)
	}
	h := sha256.Sum256(modulo)
	if hex.EncodeToString(h[:]) != strings.ToLower(m.SHA256) {
		return fmt.Errorf("%w: hash del módulo no coincide", ErrNoAutorizado)
	}
	if !ed25519.Verify(publica, mensaje(m), m.Firma) {
		return fmt.Errorf("%w: firma inválida", ErrNoAutorizado)
	}
	permitidos := map[string]bool{}
	for _, p := range concedidos {
		permitidos[p] = true
	}
	for _, p := range m.Permisos {
		if !permitidos[p] {
			return fmt.Errorf("%w: permiso no concedido %q", ErrNoAutorizado, p)
		}
	}
	if _, err := AnalizarWasm(modulo); err != nil {
		return err
	}
	return nil
}

type InfoWasm struct {
	Secciones     []int
	Importaciones []string // "modulo.nombre"
	Exportaciones []string
}

// AnalizarWasm recorre secciones y nombres import/export (sin ejecutar).
func AnalizarWasm(data []byte) (*InfoWasm, error) {
	if len(data) < 8 || string(data[:4]) != "\x00asm" {
		return nil, errors.New("no es módulo Wasm (magia ausente)")
	}
	if data[4] != 1 {
		return nil, fmt.Errorf("versión Wasm %d fuera del subconjunto", data[4])
	}
	info := &InfoWasm{}
	pos := 8
	leerU32 := func() (uint32, error) {
		var v uint32
		var s uint
		for {
			if pos >= len(data) {
				return 0, errors.New("Wasm truncado")
			}
			c := data[pos]
			pos++
			v |= uint32(c&0x7f) << s
			if c&0x80 == 0 {
				return v, nil
			}
			s += 7
			if s > 35 {
				return 0, errors.New("LEB128 demasiado largo")
			}
		}
	}
	leerNombre := func() (string, error) {
		n, err := leerU32()
		if err != nil || pos+int(n) > len(data) {
			return "", errors.New("nombre Wasm truncado")
		}
		s := string(data[pos : pos+int(n)])
		pos += int(n)
		return s, nil
	}
	for pos < len(data) {
		id := int(data[pos])
		pos++
		tam, err := leerU32()
		if err != nil || pos+int(tam) > len(data) {
			return nil, errors.New("sección Wasm truncada")
		}
		fin := pos + int(tam)
		info.Secciones = append(info.Secciones, id)
		if id == 2 || id == 7 { // import / export
			cuenta, err := leerU32()
			if err != nil {
				return nil, err
			}
			for i := uint32(0); i < cuenta; i++ {
				if id == 2 {
					mod, err := leerNombre()
					if err != nil {
						return nil, err
					}
					nombre, err := leerNombre()
					if err != nil {
						return nil, err
					}
					info.Importaciones = append(info.Importaciones, mod+"."+nombre)
					if pos >= fin {
						return nil, errors.New("import truncado")
					}
					kind := data[pos]
					pos++
					// saltar descripción según kind (subconjunto: func=índice, table/mem/global acotado)
					switch kind {
					case 0: // func: typeidx
						if _, err := leerU32(); err != nil {
							return nil, err
						}
					case 1: // table: elemtype + limits
						pos++
						flags, err := leerU32()
						if err != nil {
							return nil, err
						}
						if _, err := leerU32(); err != nil {
							return nil, err
						}
						if flags&1 != 0 {
							if _, err := leerU32(); err != nil {
								return nil, err
							}
						}
					case 2: // memory: limits
						flags, err := leerU32()
						if err != nil {
							return nil, err
						}
						if _, err := leerU32(); err != nil {
							return nil, err
						}
						if flags&1 != 0 {
							if _, err := leerU32(); err != nil {
								return nil, err
							}
						}
					case 3: // global: valtype + mut
						pos += 2
					default:
						return nil, fmt.Errorf("kind de import %d fuera del subconjunto", kind)
					}
				} else {
					nombre, err := leerNombre()
					if err != nil {
						return nil, err
					}
					info.Exportaciones = append(info.Exportaciones, nombre)
					pos++ // kind
					if _, err := leerU32(); err != nil {
						return nil, err
					}
				}
			}
		}
		pos = fin
	}
	return info, nil
}
