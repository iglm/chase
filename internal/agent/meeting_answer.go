package agent

import (
	"strings"
	"time"

	"github.com/iglm/chase/internal/meeting"
)

// meetingAnswer: local meeting mode in natural language.
func (a *Agent) meetingAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	store := meeting.NewStore(a.Cerebro)
	switch {
	case low == "modo reunion" || low == "modo reunión" || strings.Contains(low, "como funciona el modo reunion") || strings.Contains(low, "cómo funciona el modo reunión"):
		return det("🔴 " + meeting.Transparency() + "\n\nPara empezar: «empieza reunión con consentimiento de todos». Luego pega o dicta fragmentos con «transcripción: …» y cierra con «cierra reunión y haz el acta».")
	case strings.HasPrefix(low, "empieza reunion") || strings.HasPrefix(low, "empieza reunión") || strings.HasPrefix(low, "inicia reunion") || strings.HasPrefix(low, "inicia reunión"):
		consent := strings.Contains(low, "consentimiento")
		title := "Reunión"
		if i := strings.Index(low, ":"); i >= 0 && i+1 < len(trim) {
			title = strings.TrimSpace(trim[i+1:])
		}
		sess, err := store.Start(title, consent, time.Now())
		if err != nil {
			return det("No empecé la reunión: " + err.Error())
		}
		return det("🔴 Grabación local ACTIVA — " + sess.Title + ". Consentimiento declarado. No hay bot en la llamada ni nube. Pega o dicta fragmentos con «transcripción: …». Para terminar: «cierra reunión y haz el acta».")
	case strings.HasPrefix(low, "transcripcion:") || strings.HasPrefix(low, "transcripción:"):
		text := strings.TrimSpace(trim[strings.Index(trim, ":")+1:])
		sess, err := store.AddChunk(text)
		if err != nil {
			return det("No guardé el fragmento: " + err.Error())
		}
		return det("🔴 Grabación local ACTIVA — fragmento guardado en " + sess.Title + " (" + itoa(len(sess.Chunks)) + " fragmentos). Sigue dictando o cierra con «cierra reunión y haz el acta».")
	case strings.Contains(low, "cierra reunion") || strings.Contains(low, "cierra reunión") || strings.Contains(low, "termina reunion") || strings.Contains(low, "termina reunión"):
		sess, acta, err := store.Close()
		if err != nil {
			return det("No cerré la reunión: " + err.Error())
		}
		return det("Grabación detenida. Acta local guardada en reuniones/" + sess.ID + ".md\n\n" + acta)
	case strings.HasPrefix(low, "busca en reuniones") || strings.HasPrefix(low, "buscar en reuniones"):
		q := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(low, "busca en reuniones"), "buscar en reuniones"))
		hits, err := store.Search(q)
		if err != nil {
			return det("No pude buscar en reuniones locales: " + err.Error())
		}
		if len(hits) == 0 {
			return det("No encontré actas locales con «" + q + "».")
		}
		return det("Actas locales encontradas: " + strings.Join(hits, ", "))
	}
	return Reply{}, false
}
