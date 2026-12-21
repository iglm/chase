// Paquete ipredes: capacidad 98, direcciones IP y subredes
// (equivalente acotado del módulo ipaddress de Python, sobre net/netip).
package ipredes

import (
	"fmt"
	"math/big"
	"net/netip"
)

// Red es una subred CIDR ya enmascarada.
type Red = netip.Prefix

// AnalizarRed acepta "192.168.1.7/24" y devuelve la red enmascarada,
// como ipaddress.ip_network(..., strict=False).
func AnalizarRed(s string) (Red, error) {
	p, err := netip.ParsePrefix(s)
	if err != nil {
		return Red{}, err
	}
	return p.Masked(), nil
}

// AnalizarIP analiza una dirección.
func AnalizarIP(s string) (netip.Addr, error) { return netip.ParseAddr(s) }

// NumDirecciones: 2^(bits-prefijo), exacto también en IPv6 (big.Int).
func NumDirecciones(r Red) *big.Int {
	bits := r.Addr().BitLen()
	return new(big.Int).Lsh(big.NewInt(1), uint(bits-r.Bits()))
}

// Primera y Ultima dirección de la red (red y difusión en IPv4).
func Primera(r Red) netip.Addr { return r.Masked().Addr() }
func Ultima(r Red) netip.Addr {
	a := r.Masked().Addr()
	b := a.As16()
	if a.Is4() {
		b4 := a.As4()
		for i := r.Bits(); i < 32; i++ {
			b4[i/8] |= 1 << (7 - uint(i%8))
		}
		return netip.AddrFrom4(b4)
	}
	for i := r.Bits(); i < 128; i++ {
		b[i/8] |= 1 << (7 - uint(i%8))
	}
	return netip.AddrFrom16(b)
}

// Mascara devuelve la máscara de red ("255.255.255.0" o forma IPv6).
func Mascara(r Red) string {
	bits := r.Addr().BitLen()
	if r.Addr().Is4() {
		var b [4]byte
		for i := 0; i < r.Bits(); i++ {
			b[i/8] |= 1 << (7 - uint(i%8))
		}
		return netip.AddrFrom4(b).String()
	}
	var b [16]byte
	for i := 0; i < r.Bits(); i++ {
		b[i/8] |= 1 << (7 - uint(i%8))
	}
	_ = bits
	return netip.AddrFrom16(b).String()
}

// Contiene dice si la IP está en la red.
func Contiene(r Red, ip netip.Addr) bool { return r.Contains(ip) }

// Solapa dice si dos redes se cruzan (overlaps de ipaddress).
func Solapa(a, b Red) bool {
	return a.Contains(Primera(b)) || a.Contains(Ultima(b)) || b.Contains(Primera(a))
}

// Subredes divide en subredes del nuevo prefijo, con tope de seguridad.
func Subredes(r Red, nuevoPrefijo, max int) ([]Red, error) {
	if nuevoPrefijo < r.Bits() || nuevoPrefijo > r.Addr().BitLen() {
		return nil, fmt.Errorf("ipredes: prefijo %d fuera de rango para %s", nuevoPrefijo, r)
	}
	n := 1 << uint(nuevoPrefijo-r.Bits())
	if nuevoPrefijo-r.Bits() > 30 || n > max {
		return nil, fmt.Errorf("ipredes: %d subredes supera el tope %d", n, max)
	}
	out := make([]Red, 0, n)
	actual := Primera(r)
	paso := new(big.Int).Lsh(big.NewInt(1), uint(r.Addr().BitLen()-nuevoPrefijo))
	for i := 0; i < n; i++ {
		out = append(out, netip.PrefixFrom(actual, nuevoPrefijo))
		actual = sumar(actual, paso)
	}
	return out, nil
}

func sumar(a netip.Addr, n *big.Int) netip.Addr {
	b := a.As16()
	v := new(big.Int).SetBytes(b[:])
	v.Add(v, n)
	var out [16]byte
	v.FillBytes(out[:])
	if a.Is4() {
		var b4 [4]byte
		copy(b4[:], out[12:])
		return netip.AddrFrom4(b4)
	}
	return netip.AddrFrom16(out)
}

// Anfitriones enumera direcciones utilizables: en IPv4 excluye red y
// difusión salvo /31 y /32 (como hosts() de ipaddress); en IPv6 excluye
// solo la dirección de red. Tope obligatorio para no enumerar un /8.
func Anfitriones(r Red, max int) ([]netip.Addr, error) {
	total := NumDirecciones(r)
	if !total.IsInt64() || total.Int64() > int64(max)+2 {
		return nil, fmt.Errorf("ipredes: red %s demasiado grande para enumerar (tope %d)", r, max)
	}
	primera, ultima := Primera(r), Ultima(r)
	inicio, fin := primera, ultima
	if r.Addr().Is4() {
		if r.Bits() <= 30 {
			inicio, fin = primera.Next(), ultima.Prev()
		}
	} else if r.Bits() < 128 {
		inicio = primera.Next()
	}
	var out []netip.Addr
	for a := inicio; ; a = a.Next() {
		out = append(out, a)
		if a == fin || len(out) > max {
			break
		}
	}
	if len(out) > max {
		return nil, fmt.Errorf("ipredes: más de %d anfitriones", max)
	}
	return out, nil
}

// Clasificación. Ojo, divergencia declarada frente a ipaddress: IsPrivate
// de Go cubre RFC 1918 y ULA; el is_private de Python incluye además
// redes de documentación, loopback y enlace local.
func EsPrivada(ip netip.Addr) bool  { return ip.IsPrivate() }
func EsGlobal(ip netip.Addr) bool   { return ip.IsGlobalUnicast() }
func EsLoopback(ip netip.Addr) bool { return ip.IsLoopback() }
func EsEnlaceLocal(ip netip.Addr) bool {
	return ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}
func EsMulticast(ip netip.Addr) bool { return ip.IsMulticast() }
