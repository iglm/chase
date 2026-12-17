package tools

import "strings"

// TrimURLPunctuation recorta la puntuación de la frase que se pega al
// final de una URL o host extraído de texto libre: «(https://x.co/v1)»,
// «chase.lucasmateo.cloud)», «https://x.co,». Sin esto el DNS buscaba
// «chase.lucasmateo.cloud)» y fallaba con no such host. Los cierres
// balanceados dentro de la URL se conservan.
func TrimURLPunctuation(s string) string {
	s = strings.TrimSpace(s)
	for len(s) > 0 {
		last := s[len(s)-1]
		switch last {
		case '.', ',', ';', ':', '!', '?', '"', '\'':
			s = s[:len(s)-1]
		case ')', ']', '}':
			open := map[byte]byte{')': '(', ']': '[', '}': '{'}[last]
			if strings.Count(s, string(open)) >= strings.Count(s, string(last)) {
				return s
			}
			s = s[:len(s)-1]
		default:
			return s
		}
	}
	return s
}
