package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/router"
	"github.com/iglm/chase/internal/session"
)

// M-317: Lucas's exact gold question goes to cited web research
// alone; Chase never answers by asking him to rephrase.
func TestMarketGoldIntentExecutesAlone(t *testing.T) {
	q, research, ok := naturalWebIntent("puedes analizar el oro, está en tendencia al alza o ala baja?")
	if !ok || !research || !strings.Contains(q, "oro") || !strings.Contains(q, "tendencia") {
		t.Fatalf("market intent: q=%q research=%v ok=%v", q, research, ok)
	}
}

// M-318: a Telegram document is read from bytes, stays in the
// thread, and "según este documento" answers from its content.
func TestDocumentInSessionFollowUpRioPijao(t *testing.T) {
	a := &Agent{Sessions: session.New(""), Limits: budget.Default(), Ledger: budget.NewLedger(t.TempDir() + "/l.jsonl")}
	csv := "distrito,estado\nRio Pijao Morro Azul,avanza en el valle con 95 hectareas\nOtro,sin novedad\n"
	rep, err := a.AnswerDocumentInSession("telegram:1", "seguimiento.csv", []byte(csv), "")
	if err != nil || strings.Contains(rep.Text, "comando no lo conozco") || !strings.Contains(rep.Text, "seguimiento.csv") {
		t.Fatalf("document ficha: err=%v rep=%+v", err, rep)
	}
	sess := a.Sessions.Get("telegram:1")
	rep2, ok := a.documentAnswer("como va río Pijao Morro azul en el valle según este documento", false, sess)
	if !ok || !strings.Contains(rep2.Text, "95 hectareas") {
		t.Fatalf("follow-up from document: ok=%v rep=%+v", ok, rep2)
	}
}

// M-318/M-319: a temp path is never an unknown slash command.
func TestTempPathIsNotSlashCommand(t *testing.T) {
	r := &router.Router{}
	res := r.Route("/tmp/chase-doc-1104180936/seguimiento.xlsx")
	if res.Handled && strings.Contains(res.Answer, "comando no lo conozco") {
		t.Fatalf("path treated as command: %+v", res)
	}
}

// M-320: image without auxiliary slot delivers local SVG now,
// never "repíteme el pedido".
func TestAuxImageLocalFallbackNeverReturnsTask(t *testing.T) {
	dir := t.TempDir()
	a := &Agent{Client: &model.Client{}, LedgerPath: dir + "/l.jsonl", Cerebro: dir}
	rep, ok := a.auxToolAnswer("genera una imagen de un shih tzu", "genera una imagen de un shih tzu")
	if !ok || strings.Contains(rep.Text, "repíteme") || !strings.Contains(rep.Text, "SVG") {
		t.Fatalf("aux local fallback: ok=%v rep=%+v", ok, rep)
	}
}

// M-320: open budget profile breathes; daily cap stays hard.
func TestBudgetOpenProfile(t *testing.T) {
	d := budget.Default()
	if d.MaxInputPerTurn < 4000 || d.MaxOutputPerTurn < 1500 || d.MaxPerDay != 50000 {
		t.Fatalf("open profile: %+v", d)
	}
	if budget.Profiles()["profundo"].MaxOutputPerTurn != 3000 {
		t.Fatalf("deep profile missing")
	}
}
