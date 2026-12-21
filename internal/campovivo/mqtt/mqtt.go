// Package mqtt es un cliente MQTT 3.1.1 nativo básico (solo stdlib):
// CONNECT, PUBLISH QoS 0/1, SUBSCRIBE, PINGREQ y parseo de respuestas,
// para sensores de clima/suelo. No es un broker ni cubre QoS 2, TLS lo
// aporta el llamador pasando una conexión ya envuelta (crypto/tls).
package mqtt

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	pktConnect    = 1
	pktConnack    = 2
	pktPublish    = 3
	pktPuback     = 4
	pktSubscribe  = 8
	pktSuback     = 9
	pktPingreq    = 12
	pktPingresp   = 13
	pktDisconnect = 14
)

// CodificarLongitudRestante: varint MQTT (7 bits por byte, LSB primero).
func CodificarLongitudRestante(n int) ([]byte, error) {
	if n < 0 || n > 268435455 {
		return nil, errors.New("mqtt: longitud restante fuera de rango")
	}
	var out []byte
	for {
		b := byte(n % 128)
		n /= 128
		if n > 0 {
			b |= 0x80
		}
		out = append(out, b)
		if n == 0 {
			return out, nil
		}
	}
}

func decodificarLongitudRestante(r *bufio.Reader) (int, error) {
	mult, valor := 1, 0
	for i := 0; i < 4; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		valor += int(b&0x7f) * mult
		if b&0x80 == 0 {
			return valor, nil
		}
		mult *= 128
	}
	return 0, errors.New("mqtt: longitud restante malformada (>4 bytes)")
}

func campoUTF(s string) []byte {
	out := make([]byte, 2+len(s))
	binary.BigEndian.PutUint16(out, uint16(len(s)))
	copy(out[2:], s)
	return out
}

func paquete(tipo, flags byte, cuerpo []byte) ([]byte, error) {
	lr, err := CodificarLongitudRestante(len(cuerpo))
	if err != nil {
		return nil, err
	}
	out := []byte{tipo<<4 | flags}
	out = append(out, lr...)
	return append(out, cuerpo...), nil
}

// PaqueteConnect construye CONNECT 3.1.1 (clean session, keepalive dado).
func PaqueteConnect(clienteID, usuario, clave string, keepaliveSeg int) ([]byte, error) {
	if clienteID == "" || len(clienteID) > 65535 {
		return nil, errors.New("mqtt: client id vacío o demasiado largo")
	}
	if keepaliveSeg < 0 || keepaliveSeg > 65535 {
		return nil, errors.New("mqtt: keepalive fuera de rango")
	}
	var flags byte = 0x02 // clean session
	if usuario != "" {
		flags |= 0x80
	}
	if clave != "" {
		if usuario == "" {
			return nil, errors.New("mqtt: clave sin usuario no va en CONNECT")
		}
		flags |= 0x40
	}
	cuerpo := campoUTF("MQTT")
	cuerpo = append(cuerpo, 4, flags, byte(keepaliveSeg>>8), byte(keepaliveSeg))
	cuerpo = append(cuerpo, campoUTF(clienteID)...)
	if usuario != "" {
		cuerpo = append(cuerpo, campoUTF(usuario)...)
	}
	if clave != "" {
		cuerpo = append(cuerpo, campoUTF(clave)...)
	}
	return paquete(pktConnect, 0, cuerpo)
}

// PaquetePublish QoS 0 o 1 (QoS 2 no declarado en este cliente básico).
func PaquetePublish(topico string, payload []byte, qos int, packetID uint16, retenido bool) ([]byte, error) {
	if err := ValidarTopicoPublicacion(topico); err != nil {
		return nil, err
	}
	if qos != 0 && qos != 1 {
		return nil, errors.New("mqtt: solo QoS 0/1 en este cliente")
	}
	if qos == 1 && packetID == 0 {
		return nil, errors.New("mqtt: QoS 1 exige packet id != 0")
	}
	flags := byte(qos << 1)
	if retenido {
		flags |= 0x01
	}
	cuerpo := campoUTF(topico)
	if qos == 1 {
		cuerpo = append(cuerpo, byte(packetID>>8), byte(packetID))
	}
	cuerpo = append(cuerpo, payload...)
	return paquete(pktPublish, flags, cuerpo)
}

func PaqueteSubscribe(packetID uint16, topico string, qos int) ([]byte, error) {
	if packetID == 0 || qos < 0 || qos > 1 {
		return nil, errors.New("mqtt: subscribe exige packet id != 0 y QoS 0/1")
	}
	if err := ValidarFiltro(topico); err != nil {
		return nil, err
	}
	cuerpo := []byte{byte(packetID >> 8), byte(packetID)}
	cuerpo = append(cuerpo, campoUTF(topico)...)
	cuerpo = append(cuerpo, byte(qos))
	return paquete(pktSubscribe, 0x02, cuerpo)
}

func PaquetePingreq() []byte    { b, _ := paquete(pktPingreq, 0, nil); return b }
func PaqueteDisconnect() []byte { b, _ := paquete(pktDisconnect, 0, nil); return b }

// ValidarTopicoPublicacion: sin comodines, no vacío.
func ValidarTopicoPublicacion(t string) error {
	if t == "" || strings.ContainsAny(t, "+#") || strings.ContainsRune(t, 0) {
		return fmt.Errorf("mqtt: tópico de publicación %q inválido", t)
	}
	return nil
}

// ValidarFiltro: + ocupa un nivel entero, # solo al final y entero.
func ValidarFiltro(f string) error {
	if f == "" {
		return errors.New("mqtt: filtro vacío")
	}
	niveles := strings.Split(f, "/")
	for i, n := range niveles {
		if strings.Contains(n, "#") && (n != "#" || i != len(niveles)-1) {
			return fmt.Errorf("mqtt: # mal puesto en filtro %q", f)
		}
		if strings.Contains(n, "+") && n != "+" {
			return fmt.Errorf("mqtt: + mal puesto en filtro %q", f)
		}
	}
	return nil
}

// CoincideTopico aplica la semántica de comodines MQTT.
func CoincideTopico(filtro, topico string) bool {
	f := strings.Split(filtro, "/")
	t := strings.Split(topico, "/")
	for i, nivel := range f {
		if nivel == "#" {
			return true
		}
		if i >= len(t) {
			return false
		}
		if nivel != "+" && nivel != t[i] {
			return false
		}
	}
	return len(f) == len(t)
}

type Paquete struct {
	Tipo          int
	Flags         byte
	Topico        string // PUBLISH
	Payload       []byte // PUBLISH
	PacketID      uint16
	CodigoRetorno int // CONNACK / SUBACK primer código
}

// LeerPaquete lee un paquete MQTT completo de un lector con buffer.
func LeerPaquete(r *bufio.Reader) (Paquete, error) {
	cab, err := r.ReadByte()
	if err != nil {
		return Paquete{}, err
	}
	p := Paquete{Tipo: int(cab >> 4), Flags: cab & 0x0f}
	n, err := decodificarLongitudRestante(r)
	if err != nil {
		return Paquete{}, err
	}
	cuerpo := make([]byte, n)
	if _, err := io.ReadFull(r, cuerpo); err != nil {
		return Paquete{}, err
	}
	switch p.Tipo {
	case pktConnack:
		if n != 2 {
			return Paquete{}, errors.New("mqtt: CONNACK malformado")
		}
		p.CodigoRetorno = int(cuerpo[1])
	case pktPublish:
		if n < 2 {
			return Paquete{}, errors.New("mqtt: PUBLISH malformado")
		}
		tl := int(binary.BigEndian.Uint16(cuerpo))
		if 2+tl > n {
			return Paquete{}, errors.New("mqtt: PUBLISH tópico truncado")
		}
		p.Topico = string(cuerpo[2 : 2+tl])
		off := 2 + tl
		if qos := (p.Flags >> 1) & 0x3; qos > 0 {
			if off+2 > n {
				return Paquete{}, errors.New("mqtt: PUBLISH sin packet id")
			}
			p.PacketID = binary.BigEndian.Uint16(cuerpo[off:])
			off += 2
		}
		p.Payload = cuerpo[off:]
	case pktPuback, pktSuback, pktSubscribe:
		if n >= 2 {
			p.PacketID = binary.BigEndian.Uint16(cuerpo)
		}
		if p.Tipo == pktSuback && n >= 3 {
			p.CodigoRetorno = int(cuerpo[2])
		}
	}
	return p, nil
}

// Cliente sobre una conexión ya abierta (tcp o tls del llamador).
type Cliente struct {
	conn   net.Conn
	r      *bufio.Reader
	mu     sync.Mutex
	nextID uint16
}

func NuevoCliente(conn net.Conn) *Cliente {
	return &Cliente{conn: conn, r: bufio.NewReader(conn), nextID: 1}
}

func (c *Cliente) escribir(b []byte, timeout time.Duration) error {
	if timeout > 0 {
		c.conn.SetWriteDeadline(time.Now().Add(timeout))
		defer c.conn.SetWriteDeadline(time.Time{})
	}
	_, err := c.conn.Write(b)
	return err
}

// Conectar envía CONNECT y exige CONNACK con código 0.
func (c *Cliente) Conectar(clienteID, usuario, clave string, keepaliveSeg int, timeout time.Duration) error {
	b, err := PaqueteConnect(clienteID, usuario, clave, keepaliveSeg)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.escribir(b, timeout); err != nil {
		return err
	}
	if timeout > 0 {
		c.conn.SetReadDeadline(time.Now().Add(timeout))
		defer c.conn.SetReadDeadline(time.Time{})
	}
	p, err := LeerPaquete(c.r)
	if err != nil {
		return err
	}
	if p.Tipo != pktConnack {
		return fmt.Errorf("mqtt: se esperaba CONNACK, llegó tipo %d", p.Tipo)
	}
	if p.CodigoRetorno != 0 {
		return fmt.Errorf("mqtt: broker rechazó conexión, código CONNACK %d", p.CodigoRetorno)
	}
	return nil
}

// Publicar QoS 0/1; en QoS 1 espera PUBACK con el mismo packet id.
func (c *Cliente) Publicar(topico string, payload []byte, qos int, retenido bool, timeout time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.nextID
	c.nextID++
	if c.nextID == 0 {
		c.nextID = 1
	}
	b, err := PaquetePublish(topico, payload, qos, id, retenido)
	if err != nil {
		return err
	}
	if err := c.escribir(b, timeout); err != nil {
		return err
	}
	if qos == 1 {
		if timeout > 0 {
			c.conn.SetReadDeadline(time.Now().Add(timeout))
			defer c.conn.SetReadDeadline(time.Time{})
		}
		p, err := LeerPaquete(c.r)
		if err != nil {
			return err
		}
		if p.Tipo != pktPuback || p.PacketID != id {
			return fmt.Errorf("mqtt: se esperaba PUBACK id %d, llegó tipo %d id %d", id, p.Tipo, p.PacketID)
		}
	}
	return nil
}

// Suscribir y leer el siguiente mensaje publicado (con timeout dado).
func (c *Cliente) Suscribir(topico string, qos int, timeout time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.nextID
	c.nextID++
	b, err := PaqueteSubscribe(id, topico, qos)
	if err != nil {
		return err
	}
	if err := c.escribir(b, timeout); err != nil {
		return err
	}
	if timeout > 0 {
		c.conn.SetReadDeadline(time.Now().Add(timeout))
		defer c.conn.SetReadDeadline(time.Time{})
	}
	p, err := LeerPaquete(c.r)
	if err != nil {
		return err
	}
	if p.Tipo != pktSuback || p.PacketID != id {
		return fmt.Errorf("mqtt: se esperaba SUBACK id %d, llegó tipo %d", id, p.Tipo)
	}
	if p.CodigoRetorno == 0x80 {
		return errors.New("mqtt: suscripción rechazada por el broker")
	}
	return nil
}

// LeerMensaje bloquea hasta el próximo paquete (PUBLISH esperado).
func (c *Cliente) LeerMensaje(timeout time.Duration) (Paquete, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if timeout > 0 {
		c.conn.SetReadDeadline(time.Now().Add(timeout))
		defer c.conn.SetReadDeadline(time.Time{})
	}
	return LeerPaquete(c.r)
}

func (c *Cliente) Ping(timeout time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.escribir(PaquetePingreq(), timeout)
}

func (c *Cliente) Cerrar() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.escribir(PaqueteDisconnect(), 2*time.Second)
	return c.conn.Close()
}
