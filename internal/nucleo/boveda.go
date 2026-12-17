// Package nucleo: tanda 2, tramo núcleo. Solo stdlib.
// Idea 61: bóveda de memorias/audios cifrada por fragmentos.
package nucleo

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
)

// PBKDF2-HMAC-SHA256 (stdlib no lo trae; implementación estándar RFC 8018).
func pbkdf2(pass, salt []byte, iter, keyLen int) []byte {
	hLen := sha256.Size
	blocks := (keyLen + hLen - 1) / hLen
	var dk []byte
	for b := 1; b <= blocks; b++ {
		mac := hmac.New(sha256.New, pass)
		mac.Write(salt)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], uint32(b))
		mac.Write(buf[:])
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < iter; i++ {
			mac = hmac.New(sha256.New, pass)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

const (
	vaultIter      = 210_000
	vaultChunkSize = 64 * 1024
	verifierPlain  = "chase-boveda-v1"
)

// Fragmento sellado: nonce+ciphertext AES-256-GCM en base64.
type Fragmento struct {
	Indice int    `json:"indice"`
	Datos  string `json:"datos"`
}

type ItemBoveda struct {
	ID         string      `json:"id"`
	Tipo       string      `json:"tipo"` // memoria | audio | otro
	Titulo     string      `json:"titulo"`
	Bytes      int         `json:"bytes"`
	Fragmentos []Fragmento `json:"fragmentos"`
}

// Boveda guarda solo texto cifrado; la clave vive en memoria tras Desbloquear.
type Boveda struct {
	mu        sync.Mutex
	Sal       string                 `json:"sal"`
	Verif     string                 `json:"verificador"`
	Iter      int                    `json:"iteraciones"`
	Items     map[string]*ItemBoveda `json:"items"`
	clave     []byte
	chunkSize int
}

func NuevaBoveda(frase string) (*Boveda, error) {
	if len(frase) < 8 {
		return nil, errors.New("frase de desbloqueo demasiado corta (mínimo 8)")
	}
	sal := make([]byte, 16)
	if _, err := rand.Read(sal); err != nil {
		return nil, err
	}
	b := &Boveda{Sal: base64.StdEncoding.EncodeToString(sal), Iter: vaultIter,
		Items: map[string]*ItemBoveda{}, chunkSize: vaultChunkSize}
	b.clave = pbkdf2([]byte(frase), sal, b.Iter, 32)
	v, err := b.sellar([]byte(verifierPlain))
	if err != nil {
		return nil, err
	}
	b.Verif = v
	return b, nil
}

func (b *Boveda) gcm() (cipher.AEAD, error) {
	if len(b.clave) != 32 {
		return nil, errors.New("bóveda bloqueada")
	}
	blk, err := aes.NewCipher(b.clave)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(blk)
}

func (b *Boveda) sellar(claro []byte) (string, error) {
	g, err := b.gcm()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, claro, nil)), nil
}

func (b *Boveda) abrir(sellado string) ([]byte, error) {
	g, err := b.gcm()
	if err != nil {
		return nil, err
	}
	raw, err := base64.StdEncoding.DecodeString(sellado)
	if err != nil || len(raw) < g.NonceSize() {
		return nil, errors.New("fragmento corrupto")
	}
	return g.Open(nil, raw[:g.NonceSize()], raw[g.NonceSize():], nil)
}

// Desbloquear deriva la clave y la comprueba contra el verificador.
func (b *Boveda) Desbloquear(frase string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	sal, err := base64.StdEncoding.DecodeString(b.Sal)
	if err != nil {
		return err
	}
	b.clave = pbkdf2([]byte(frase), sal, b.Iter, 32)
	claro, err := b.abrir(b.Verif)
	if err != nil || string(claro) != verifierPlain {
		b.clave = nil
		return errors.New("frase incorrecta")
	}
	if b.chunkSize == 0 {
		b.chunkSize = vaultChunkSize
	}
	return nil
}

// Bloquear borra la clave de memoria; los fragmentos quedan cifrados.
func (b *Boveda) Bloquear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := range b.clave {
		b.clave[i] = 0
	}
	b.clave = nil
}

func (b *Boveda) Desbloqueada() bool { return len(b.clave) == 32 }

// Guardar parte el contenido en fragmentos cifrados independientes:
// leer un fragmento no exige descifrar el resto (audio largo, memoria).
func (b *Boveda) Guardar(id, tipo, titulo string, datos []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if id == "" || (tipo != "memoria" && tipo != "audio" && tipo != "otro") {
		return fmt.Errorf("id o tipo inválido: %q %q", id, tipo)
	}
	cs := b.chunkSize
	if cs <= 0 {
		cs = vaultChunkSize
	}
	it := &ItemBoveda{ID: id, Tipo: tipo, Titulo: titulo, Bytes: len(datos)}
	if len(datos) == 0 {
		datos = []byte{}
		it.Fragmentos = []Fragmento{}
	}
	for i, off := 0, 0; off < len(datos); i, off = i+1, off+cs {
		end := off + cs
		if end > len(datos) {
			end = len(datos)
		}
		s, err := b.sellar(datos[off:end])
		if err != nil {
			return err
		}
		it.Fragmentos = append(it.Fragmentos, Fragmento{Indice: i, Datos: s})
	}
	if b.Items == nil {
		b.Items = map[string]*ItemBoveda{}
	}
	b.Items[id] = it
	return nil
}

// LeerFragmento descifra un solo fragmento (acceso por fragmentos, idea 61).
func (b *Boveda) LeerFragmento(id string, indice int) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	it, ok := b.Items[id]
	if !ok {
		return nil, errors.New("no existe: " + id)
	}
	for _, f := range it.Fragmentos {
		if f.Indice == indice {
			return b.abrir(f.Datos)
		}
	}
	return nil, fmt.Errorf("fragmento %d fuera de rango", indice)
}

func (b *Boveda) Leer(id string) ([]byte, error) {
	b.mu.Lock()
	it, ok := b.Items[id]
	b.mu.Unlock()
	if !ok {
		return nil, errors.New("no existe: " + id)
	}
	var out []byte
	for i := range it.Fragmentos {
		parte, err := b.LeerFragmento(id, i)
		if err != nil {
			return nil, err
		}
		out = append(out, parte...)
	}
	return out, nil
}

// Indice lista metadatos sin descifrar contenido.
func (b *Boveda) Indice() []ItemBoveda {
	var out []ItemBoveda
	for _, it := range b.Items {
		copia := *it
		copia.Fragmentos = nil
		out = append(out, copia)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Exportar/Importar: solo viaja lo cifrado, nunca la clave ni la frase.
func (b *Boveda) Exportar() ([]byte, error) {
	type exportada struct {
		Sal   string                 `json:"sal"`
		Verif string                 `json:"verificador"`
		Iter  int                    `json:"iteraciones"`
		Items map[string]*ItemBoveda `json:"items"`
	}
	return json.Marshal(exportada{b.Sal, b.Verif, b.Iter, b.Items})
}

func ImportarBoveda(raw []byte) (*Boveda, error) {
	var b Boveda
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	if b.Sal == "" || b.Verif == "" || b.Iter < 10_000 {
		return nil, errors.New("bóveda importada inválida")
	}
	b.chunkSize = vaultChunkSize
	return &b, nil // bloqueada hasta Desbloquear
}
