// Paquete mqtt: capacidad 103, cliente MQTT 3.1.1 subconjunto QoS 0/1
// (equivalente acotado de paho-mqtt): CONNECT con usuario/clave y keepalive,
// PUBLISH QoS0/1 con PUBACK, SUBSCRIBE con SUBACK, PING y DISCONNECT.
// Fuera, declarado: QoS 2, MQTT 5, TLS (se puede envolver el Dial), testamento.
package mqtt

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Opciones de conexión.
type Opciones struct {
	ClienteID    string
	Usuario      string
	Clave        string
	KeepAlive    time.Duration // 0 = 60s
	SesionLimpia bool
	Timeout      time.Duration
}

// Mensaje recibido.
type Mensaje struct {
	Tema      string
	Datos     []byte
	QoS       int
	Retenido  bool
	Duplicado bool
}

// Cliente conectado.
type Cliente struct {
	conn   net.Conn
	br     *bufio.Reader
	mu     sync.Mutex
	sigID  atomic.Uint32
	acks   sync.Map // uint16 -> chan byte (tipo de ack)
	msgs   chan Mensaje
	errs   chan error
	cerrar chan struct{}
	unaVez sync.Once
}

// Conectar abre TCP a direccion "host:puerto" (1883 por defecto si falta).
func Conectar(ctx context.Context, direccion string, op Opciones) (*Cliente, error) {
	if !strings.Contains(direccion, ":") {
		direccion += ":1883"
	}
	timeout := op.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "tcp", direccion)
	if err != nil {
		return nil, err
	}
	return conectarSobre(conn, op)
}

func conectarSobre(conn net.Conn, op Opciones) (*Cliente, error) {
	keep := op.KeepAlive
	if keep <= 0 {
		keep = 60 * time.Second
	}
	var cuerpo []byte
	cuerpo = append(cuerpo, cadena("MQTT")...)
	cuerpo = append(cuerpo, 4) // nivel 3.1.1
	var banderas byte
	if op.SesionLimpia {
		banderas |= 0x02
	}
	if op.Usuario != "" {
		banderas |= 0x80
		if op.Clave != "" {
			banderas |= 0x40
		}
	}
	cuerpo = append(cuerpo, banderas)
	seg := uint16(keep / time.Second)
	cuerpo = append(cuerpo, byte(seg>>8), byte(seg))
	id := op.ClienteID
	if id == "" {
		id = fmt.Sprintf("chase-%d", time.Now().UnixNano()%1000000)
	}
	cuerpo = append(cuerpo, cadena(id)...)
	if op.Usuario != "" {
		cuerpo = append(cuerpo, cadena(op.Usuario)...)
		if op.Clave != "" {
			cuerpo = append(cuerpo, cadena(op.Clave)...)
		}
	}
	timeout := op.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	conn.SetDeadline(time.Now().Add(timeout))
	if err := escribirPaquete(conn, 0x10, cuerpo); err != nil {
		conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	tipo, datos, err := leerPaquete(br)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if tipo != 0x20 || len(datos) < 2 {
		conn.Close()
		return nil, fmt.Errorf("mqtt: respuesta inesperada %02x al CONNECT", tipo)
	}
	if datos[1] != 0 {
		conn.Close()
		return nil, fmt.Errorf("mqtt: CONNACK rechazado, código %d", datos[1])
	}
	conn.SetDeadline(time.Time{})
	c := &Cliente{conn: conn, br: br, msgs: make(chan Mensaje, 64), errs: make(chan error, 1), cerrar: make(chan struct{})}
	go c.bucle()
	go c.latido(keep)
	return c, nil
}

func cadena(s string) []byte {
	b := make([]byte, 2+len(s))
	binary.BigEndian.PutUint16(b, uint16(len(s)))
	copy(b[2:], s)
	return b
}

func escribirPaquete(w io.Writer, tipo byte, cuerpo []byte) error {
	cab := []byte{tipo}
	n := len(cuerpo)
	for {
		digito := byte(n % 128)
		n /= 128
		if n > 0 {
			digito |= 0x80
		}
		cab = append(cab, digito)
		if n == 0 {
			break
		}
	}
	if _, err := w.Write(cab); err != nil {
		return err
	}
	_, err := w.Write(cuerpo)
	return err
}

func leerPaquete(r io.Reader) (byte, []byte, error) {
	var uno [1]byte
	if _, err := io.ReadFull(r, uno[:]); err != nil {
		return 0, nil, err
	}
	tipo := uno[0]
	largo, mult := 0, 1
	for i := 0; i < 4; i++ {
		if _, err := io.ReadFull(r, uno[:]); err != nil {
			return 0, nil, err
		}
		largo += int(uno[0]&0x7f) * mult
		mult *= 128
		if uno[0]&0x80 == 0 {
			break
		}
		if i == 3 {
			return 0, nil, errors.New("mqtt: longitud restante inválida")
		}
	}
	if largo > 16<<20 {
		return 0, nil, fmt.Errorf("mqtt: paquete de %d bytes supera el tope", largo)
	}
	cuerpo := make([]byte, largo)
	_, err := io.ReadFull(r, cuerpo)
	return tipo, cuerpo, err
}

func (c *Cliente) bucle() {
	for {
		tipo, datos, err := leerPaquete(c.br)
		if err != nil {
			select {
			case c.errs <- err:
			default:
			}
			return
		}
		switch tipo & 0xf0 {
		case 0x30: // PUBLISH entrante
			m, id, ok := analizarPublish(tipo, datos)
			if !ok {
				continue
			}
			if m.QoS == 1 {
				c.enviar(0x40, []byte{byte(id >> 8), byte(id)}) // PUBACK
			}
			select {
			case c.msgs <- m:
			case <-c.cerrar:
				return
			}
		case 0x40, 0x90, 0xd0: // PUBACK, SUBACK, PINGRESP
			if len(datos) >= 2 {
				id := binary.BigEndian.Uint16(datos[:2])
				if ch, ok := c.acks.LoadAndDelete(id); ok {
					ch.(chan byte) <- tipo
				}
			}
			if tipo&0xf0 == 0xd0 {
				if ch, ok := c.acks.LoadAndDelete(uint16(0)); ok {
					ch.(chan byte) <- tipo
				}
			}
		}
	}
}

func analizarPublish(tipo byte, datos []byte) (Mensaje, uint16, bool) {
	if len(datos) < 2 {
		return Mensaje{}, 0, false
	}
	largo := int(binary.BigEndian.Uint16(datos[:2]))
	if len(datos) < 2+largo {
		return Mensaje{}, 0, false
	}
	m := Mensaje{
		Tema:      string(datos[2 : 2+largo]),
		QoS:       int(tipo>>1) & 0x03,
		Retenido:  tipo&0x01 != 0,
		Duplicado: tipo&0x08 != 0,
	}
	pos := 2 + largo
	var id uint16
	if m.QoS > 0 {
		if len(datos) < pos+2 {
			return m, 0, false
		}
		id = binary.BigEndian.Uint16(datos[pos:])
		pos += 2
	}
	m.Datos = append([]byte(nil), datos[pos:]...)
	return m, id, true
}

func (c *Cliente) enviar(tipo byte, cuerpo []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return escribirPaquete(c.conn, tipo, cuerpo)
}

func (c *Cliente) latido(keep time.Duration) {
	t := time.NewTicker(keep / 2)
	defer t.Stop()
	for {
		select {
		case <-c.cerrar:
			return
		case <-t.C:
			c.enviar(0xc0, nil) // PINGREQ
		}
	}
}

func (c *Cliente) esperarAck(ctx context.Context, id uint16) error {
	ch := make(chan byte, 1)
	c.acks.Store(id, ch)
	defer c.acks.Delete(id)
	select {
	case <-ch:
		return nil
	case err := <-c.errs:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Publicar envía un mensaje; QoS 1 espera el PUBACK.
func (c *Cliente) Publicar(ctx context.Context, tema string, datos []byte, qos int, retenido bool) error {
	if qos < 0 || qos > 1 {
		return fmt.Errorf("mqtt: QoS %d fuera del subconjunto 0/1", qos)
	}
	if strings.ContainsAny(tema, "+#") {
		return fmt.Errorf("mqtt: el tema de publicación no admite comodines")
	}
	tipo := byte(0x30 | qos<<1)
	if retenido {
		tipo |= 0x01
	}
	cuerpo := cadena(tema)
	var id uint16
	if qos == 1 {
		id = uint16(c.sigID.Add(1))
		if id == 0 {
			id = uint16(c.sigID.Add(1))
		}
		// Registrar antes de enviar para no perder un PUBACK rápido.
		ch := make(chan byte, 1)
		c.acks.Store(id, ch)
		defer c.acks.Delete(id)
		cuerpo = append(cuerpo, byte(id>>8), byte(id))
		cuerpo = append(cuerpo, datos...)
		if err := c.enviar(tipo, cuerpo); err != nil {
			return err
		}
		select {
		case <-ch:
			return nil
		case err := <-c.errs:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	cuerpo = append(cuerpo, datos...)
	return c.enviar(tipo, cuerpo)
}

// Suscribirse a un filtro de tema con QoS 0/1; espera el SUBACK.
func (c *Cliente) Suscribirse(ctx context.Context, filtro string, qos int) error {
	if qos < 0 || qos > 1 {
		return fmt.Errorf("mqtt: QoS %d fuera del subconjunto 0/1", qos)
	}
	id := uint16(c.sigID.Add(1))
	if id == 0 {
		id = uint16(c.sigID.Add(1))
	}
	ch := make(chan byte, 1)
	c.acks.Store(id, ch)
	defer c.acks.Delete(id)
	cuerpo := []byte{byte(id >> 8), byte(id)}
	cuerpo = append(cuerpo, cadena(filtro)...)
	cuerpo = append(cuerpo, byte(qos))
	if err := c.enviar(0x82, cuerpo); err != nil {
		return err
	}
	select {
	case <-ch:
		return nil
	case err := <-c.errs:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Leer espera el siguiente mensaje entrante.
func (c *Cliente) Leer(ctx context.Context) (Mensaje, error) {
	select {
	case m := <-c.msgs:
		return m, nil
	case err := <-c.errs:
		return Mensaje{}, err
	case <-ctx.Done():
		return Mensaje{}, ctx.Err()
	}
}

// Desconectar envía DISCONNECT y cierra.
func (c *Cliente) Desconectar() error {
	var err error
	c.unaVez.Do(func() {
		close(c.cerrar)
		c.enviar(0xe0, nil)
		err = c.conn.Close()
	})
	return err
}

// Coincide dice si un filtro con + y # cubre un tema concreto.
func Coincide(filtro, tema string) bool {
	f := strings.Split(filtro, "/")
	t := strings.Split(tema, "/")
	for i, parte := range f {
		if parte == "#" {
			return i == len(f)-1
		}
		if i >= len(t) {
			return false
		}
		if parte != "+" && parte != t[i] {
			return false
		}
	}
	return len(f) == len(t)
}
