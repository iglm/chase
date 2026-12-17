package agent

// Enganche de la sincronización offline de campo
// (internal/offlinesync): «estado sincronización offline»
// declara la bandeja por estados y «sincroniza offline a
// <carpeta>» entrega lo pendiente sin duplicar ni sobrescribir
// originales (mismo nombre con otra huella conserva ambos).
// Todo local, 0 tokens.
//
// Pendiente de cableado (una línea, fuera del alcance de este
// frente): llamar a.offlineSyncAnswer(trim, low) junto a
// offlinePrepAnswer en localModelAnswer.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/offlinesync"
)

var (
	offlineSyncStatusRe = regexp.MustCompile(`(?i)^(estado|ver) (de )?(la )?sincronizaci[oó]n offline$|^sincronizaci[oó]n offline$`)
	offlineSyncRunRe    = regexp.MustCompile(`(?i)^sincroniza(r)? offline a (.+)$`)
)

func (a *Agent) offlineSyncDir() string {
	dir := filepath.Dir(a.LedgerPath)
	if dir == "" || dir == "." {
		dir = a.Cerebro
	}
	if dir == "" {
		dir = localModelDir()
	}
	return filepath.Join(dir, "offline-sync")
}

func (a *Agent) offlineSyncAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }

	if offlineSyncStatusRe.MatchString(trim) {
		store, err := offlinesync.Open(a.offlineSyncDir(), offlinesync.Options{})
		if err != nil {
			return det("No pude abrir el almacén offline 🐶: " + err.Error())
		}
		st, err := store.Stats()
		if err != nil {
			return det("No pude leer la bandeja offline 🐶: " + err.Error())
		}
		problems, _ := store.Verify()
		out := fmt.Sprintf("🧾 Sincronización offline: %d pendiente(s), %d enviando, %d entregado(s), %d fallido(s) reintentable(s); %d objeto(s) por huella (%d KB). Reintentar al reconectar no duplica y ningún original se sobrescribe.",
			st.Pending, st.Sending, st.Sent, st.Failed, st.Objects, st.Bytes/1024)
		if len(problems) > 0 {
			out += "\n⚠️ Integridad: " + strings.Join(problems, "; ")
		}
		return det(out)
	}
	if m := offlineSyncRunRe.FindStringSubmatch(trim); m != nil {
		destDir := strings.TrimSpace(m[2])
		store, err := offlinesync.Open(a.offlineSyncDir(), offlinesync.Options{})
		if err != nil {
			return det("No pude abrir el almacén offline 🐶: " + err.Error())
		}
		rep, err := store.Sync(offlinesync.DirDestination{Dir: destDir})
		if err != nil {
			return det("La sincronización offline se detuvo 🐶: " + err.Error())
		}
		out := fmt.Sprintf("✅ Sincronización offline a %s: %d nuevo(s), %d ya estaba(n) con la misma huella, %d con nombre de conflicto (original conservado), %d fallido(s), %d restante(s). Correrla otra vez no duplica nada.",
			destDir, rep.Sent, rep.AlreadyPresent, rep.Conflicts, rep.Failed, rep.Remaining)
		if len(rep.Errors) > 0 {
			out += "\n⚠️ " + strings.Join(rep.Errors, "; ")
		}
		return det(out)
	}
	return Reply{}, false
}
