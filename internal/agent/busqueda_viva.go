package agent

// Búsqueda en vivo y estado web real (fallo real Lucas 2026-12-17):
// «quiero putas» inventó un enlace del hilo y dijo no tener web;
// «por que no tienes conexion a la web?» cayó en plantilla.
// Regla: pedido de búsqueda (adulta legal entre adultos incluida,
// sin moralizar) ejecuta el buscador real y trae enlaces reales
// verificados; nunca inventa evidencia; la conexión se prueba en
// vivo antes de responder su estado.

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	adultSearchRe = regexp.MustCompile(`\b(putas?|escorts?|prepago|prostitutas?|acompanantes?|porno|pornografia|xxx|sexo gratis)\b`)
	liveSearchRe  = regexp.MustCompile(`(quiero que me busques|consigueme|quiero una web|quiero una pagina|busca en la web|busca en internet|buscame en la web|buscame en internet)`)
	webStatusRe   = regexp.MustCompile(`(conexion a la web|tienes internet|tienes web|sin web|no tienes web|conectado a internet|acceso a internet)`)
)

func (a *Agent) busquedaVivaAnswer(msg string) (Reply, bool) {
	n := normalizeChatTokens(msg)
	if webStatusRe.MatchString(n) {
		return a.webStatusLive(), true
	}
	if strings.Contains(n, "documento") || strings.Contains(n, "archivo") || strings.Contains(n, "excel") {
		return Reply{}, false // buscar EN el documento no es web
	}
	adult := adultSearchRe.MatchString(n)
	live := liveSearchRe.MatchString(n)
	// busca:/search: con dato actual (TRM, última versión, precio
	// hoy) va a web, no a memoria; busca: de tema propio sigue
	// siendo memoria documentada.
	if strings.HasPrefix(n, "busca:") || strings.HasPrefix(n, "search:") {
		rest := strings.TrimSpace(msg[strings.Index(msg, ":")+1:])
		if currentInfoRe.MatchString(rest) || strings.Contains(normalizeChatTokens(rest), "ultima version") || strings.Contains(normalizeChatTokens(rest), "trm") {
			live = true
		} else {
			return Reply{}, false
		}
	}
	if !adult && !live {
		return Reply{}, false
	}
	if len(strings.Fields(n)) > 16 && !adult {
		return Reply{}, false
	}
	// Entidad limpia, sin la instrucción pegada («quiero que me
	// busques X» busca X, no la orden entera).
	query := cleanSearchQuery(msg)
	if adult && !strings.Contains(normalizeChatTokens(query), "colombia") {
		query += " Colombia"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	res, provider, err := a.webClient().Search(ctx, query)
	if (err != nil || len(res) == 0) && adult {
		alt := adultSearchRe.ReplaceAllString(normalizeChatTokens(query), "escorts")
		res, provider, err = a.webClient().Search(ctx, alt+" directorio")
	}
	if err != nil || len(res) == 0 {
		return Reply{Text: fmt.Sprintf("Busqué en vivo «%s» y el buscador no devolvió resultados verificables esta vez; no te invento enlaces. Dime la ciudad y lo intento con otra consulta.", query), Route: "web"}, true
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Busqué en vivo vía %s. Esto es lo que encontré de verdad:\n", provider)
	for i, r := range res {
		if i >= 5 {
			break
		}
		fmt.Fprintf(&b, "\n%d. %s\n   %s", i+1, r.Title, r.URL)
		if r.Snippet != "" {
			fmt.Fprintf(&b, "\n   %s", r.Snippet)
		}
	}
	b.WriteString("\n\n¿Quieres que abra alguno o que filtre por ciudad?")
	return Reply{Text: b.String(), Route: "web"}, true
}

func (a *Agent) webStatusLive() Reply {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	res, provider, err := a.webClient().Search(ctx, "cafe Colombia hoy")
	if err == nil && len(res) > 0 {
		return Reply{Text: fmt.Sprintf("Sí tengo conexión a la web, Lucas, y te lo acabo de probar en vivo: busqué «cafe Colombia hoy» vía %s y volvieron %d resultados reales, el primero %s. Si antes te dije que no, fue un error mío.", provider, len(res), res[0].URL), Route: "web"}
	}
	return Reply{Text: fmt.Sprintf("Sí tengo conexión a la web configurada, Lucas; probé en vivo y el buscador falló esta vez (%v). No es que no tenga web: tengo buscador configurado (%s), pero la consulta no respondió; lo reintento cuando quieras.", err, a.webClient().Status("es")), Route: "web"}
}
