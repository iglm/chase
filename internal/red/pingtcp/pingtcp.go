// Paquete pingtcp: capacidad 96, ping limitado por TCP (sin ICMP crudo ni
// privilegios; traceroute fuera, declarado en la evaluación).
package pingtcp

import (
	"context"
	"fmt"
	"net"
	"time"
)

// Resultado de una serie de intentos de conexión TCP.
type Resultado struct {
	Direccion string
	Intentos  int
	Exitos    int
	Perdidos  int
	Minimo    time.Duration
	Maximo    time.Duration
	Promedio  time.Duration
	Errores   []error
}

// Una vez: mide el tiempo de completar el handshake TCP con host:puerto.
// Un puerto cerrado en un host vivo también prueba alcance (RST rápido),
// pero aquí cuenta como fallo con su error, sin disfrazarlo.
func Una(ctx context.Context, direccion string, timeout time.Duration) (time.Duration, error) {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	d := net.Dialer{Timeout: timeout}
	inicio := time.Now()
	conn, err := d.DialContext(ctx, "tcp", direccion)
	if err != nil {
		return time.Since(inicio), err
	}
	conn.Close()
	return time.Since(inicio), nil
}

// Serie hace n intentos separados por intervalo.
func Serie(ctx context.Context, direccion string, n int, intervalo, timeout time.Duration) (*Resultado, error) {
	if n <= 0 {
		return nil, fmt.Errorf("pingtcp: n debe ser positivo")
	}
	res := &Resultado{Direccion: direccion, Intentos: n}
	var suma time.Duration
	for i := 0; i < n; i++ {
		if i > 0 && intervalo > 0 {
			select {
			case <-ctx.Done():
				return res, ctx.Err()
			case <-time.After(intervalo):
			}
		}
		d, err := Una(ctx, direccion, timeout)
		if err != nil {
			res.Perdidos++
			res.Errores = append(res.Errores, err)
			continue
		}
		res.Exitos++
		suma += d
		if res.Minimo == 0 || d < res.Minimo {
			res.Minimo = d
		}
		if d > res.Maximo {
			res.Maximo = d
		}
	}
	if res.Exitos > 0 {
		res.Promedio = suma / time.Duration(res.Exitos)
	}
	return res, nil
}
