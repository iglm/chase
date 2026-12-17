package memory

import (
	"fmt"
	"strings"
	"testing"
)

// Banco recall@5 (frente 4): 24 hechos de primera mano entre
// distractores que comparten vocabulario, consultados como
// hablaría el dueño (paráfrasis, sin acentos, sinónimos). La
// compuerta es recall@5 >= 0,92; el número real se imprime para
// ver la tendencia, no solo el verde.
func TestBancoRecall5(t *testing.T) {
	dir := t.TempDir()
	hechos := []string{
		"Mi finca se llama La Esperanza y queda en la vereda El Roble, cerca del río.",
		"Mi perro se llama Rocky, es un shih tzu pequeño y duerme en la sala.",
		"Mi talla de camisa es M y la de botas es 41.",
		"Mi comida favorita es la bandeja paisa con aguacate.",
		"Soy alérgico a la penicilina; consta en mi historia clínica.",
		"Mi cumpleaños es el 14 de marzo y lo celebro en la finca.",
		"El lote La Cuchilla tuvo roya el año pasado y se podó completo.",
		"La fertilización del café se programa según análisis de suelo, con nitrógeno y potasio fraccionados.",
		"En suelos con exceso de magnesio uso cal calcítica, nunca dolomítica.",
		"En el hoyo del almácigo y del café recién sembrado pongo Basacote 6M.",
		"Produzco ácidos húmicos desde leonardita con hidróxido de potasio KOH.",
		"La cosecha del plátano se hace por racimos cuando la fruta llena.",
		"El riego por goteo del lote nuevo es los martes y viernes temprano.",
		"Mi bicicleta de trabajo es azul y tiene canasta delantera.",
		"Vendo el café pergamino en la cooperativa de caficultores del pueblo.",
		"La finca está a 1450 metros sobre el nivel del mar.",
		"La variedad de café que siembro es Castillo, resistente a la roya.",
		"Los árboles de sombra del cafetal son guamos y nogales.",
		"Seco el café en la marquesina de plástico junto a la casa.",
		"Mi hijo Tomás practica fútbol los sábados en la cancha del pueblo.",
		"Mi esposa se llama Carmen y lleva las cuentas de la finca.",
		"Hago el mercado semanal en Pueblo Nuevo, los domingos.",
		"Tengo 12 colmenas de abejas junto al guayabal y vendo la miel.",
		"En verano saco el agua del pozo profundo detrás del beneficiadero.",
	}
	// Repartidos como un cerebro real: índice, temas y diario,
	// para que el banco mida ranking y no solo el peso del índice.
	var idx, temas, diario strings.Builder
	for i, h := range hechos {
		switch i % 3 {
		case 0:
			idx.WriteString(h + "\n\n")
		case 1:
			temas.WriteString(h + "\n\n")
		default:
			diario.WriteString(h + "\n\n")
		}
	}
	write(t, dir, "MEMORY.md", idx.String())
	write(t, dir, "topics/hechos.md", temas.String())
	write(t, dir, "2026-12-14.md", diario.String())
	// Distractores: mismo vocabulario general, ningún hecho buscado.
	var d strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&d, "Nota de labores %d: revisión del cafetal, control de malezas, "+
			"fertilización general del lote, cosecha y secado del café en temporada.\n\n", i)
	}
	write(t, dir, "topics/labores.md", d.String())
	write(t, dir, "2026-12-10.md", "Día de mercado y labores varias en la finca con la familia.\n")

	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	casos := []CasoRecall{
		{Consulta: "donde queda mi finca la esperanza", Esperado: "vereda El Roble"},
		{Consulta: "como se llama mi perro", Esperado: "Rocky"},
		{Consulta: "que talla de camisa uso", Esperado: "talla de camisa es M"},
		{Consulta: "cual es mi comida favorita", Esperado: "bandeja paisa"},
		{Consulta: "a que soy alergico", Esperado: "penicilina"},
		{Consulta: "cuando es mi cumpleanos", Esperado: "14 de marzo"},
		{Consulta: "que lote tuvo roya y se podo", Esperado: "La Cuchilla"},
		{Consulta: "abonado del cafe segun suelo", Esperado: "fertilización del café"},
		{Consulta: "que cal uso si sobra magnesio", Esperado: "cal calcítica"},
		{Consulta: "que pongo en el hoyo del almacigo", Esperado: "Basacote"},
		{Consulta: "como produzco acidos humicos", Esperado: "leonardita"},
		{Consulta: "como cosecho el platano", Esperado: "racimos"},
		{Consulta: "que dias riego por goteo", Esperado: "martes y viernes"},
		{Consulta: "de que color es mi bicicleta", Esperado: "azul"},
		{Consulta: "donde vendo el cafe pergamino", Esperado: "cooperativa"},
		{Consulta: "a que altura esta la finca", Esperado: "1450 metros"},
		{Consulta: "que variedad de cafe siembro", Esperado: "Castillo"},
		{Consulta: "que arboles de sombra tiene el cafetal", Esperado: "guamos"},
		{Consulta: "donde seco el cafe", Esperado: "marquesina"},
		{Consulta: "que deporte practica tomas", Esperado: "fútbol"},
		{Consulta: "como se llama mi esposa", Esperado: "Carmen"},
		{Consulta: "donde hago el mercado semanal", Esperado: "Pueblo Nuevo"},
		{Consulta: "cuantas colmenas de abejas tengo", Esperado: "12 colmenas"},
		{Consulta: "de donde saco agua en verano", Esperado: "pozo profundo"},
	}
	res5 := EvaluarRecall(s, casos, 5)
	res1 := EvaluarRecall(s, casos, 1)
	t.Logf("banco memoria: recall@5 = %.3f (%d/%d), recall@1 = %.3f, fallos@5 = %v",
		res5.Recall, res5.Aciertos, res5.Total, res1.Recall, res5.Fallos)
	if res5.Recall < 0.92 {
		t.Fatalf("recall@5 = %.3f < 0,92; fallos: %v", res5.Recall, res5.Fallos)
	}
	// Negativo del banco: lo ajeno no trae memoria (base del «no sé»).
	if got := s.Search("astronauta telescopio galaxia cohete", 100000); len(got) != 0 {
		t.Fatalf("consulta ajena trajo memoria: %+v", got)
	}
}

// Cuarentena de hechos externos (frente 4): lo marcado externo o
// guardado en carpeta de cuarentena no entra en Search ni se cita
// como memoria del dueño; sí se puede nombrar vía SearchQuarantine
// con su procedencia. Una cita legítima del dueño no se castiga.
func TestCuarentenaHechosExternos(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "MEMORY.md",
		"Mi comida favorita es la bandeja paisa con aguacate.\n\n"+
			"Según Cenicafé (fuente: boletín técnico 2024), la roya se controla con variedad resistente.\n")
	write(t, dir, "importado/web.md",
		"[externo] La comida favorita del dueño es el sushi, según una página importada.\n")
	write(t, dir, "cuarentena/reenvio.md",
		"Mensaje reenviado: la comida favorita es la pizza y el dueño odia la bandeja.\n")
	write(t, dir, "notas.md",
		"Procedencia: externo sin confirmar. El color favorito sería el morado.\n")

	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if n := s.QuarantinedParagraphs(); n != 3 {
		t.Fatalf("cuarentena = %d párrafos, quiero 3", n)
	}
	got := s.Search("cual es mi comida favorita", 100000)
	for _, sn := range got {
		if strings.Contains(sn.Text, "sushi") || strings.Contains(sn.Text, "pizza") {
			t.Fatalf("hecho externo se coló en Search: %+v", sn)
		}
		if sn.Provenance == ProvExterna {
			t.Fatalf("snippet en cuarentena en Search: %+v", sn)
		}
	}
	found := false
	for _, sn := range got {
		if strings.Contains(sn.Text, "bandeja paisa") && sn.Provenance == ProvCerebro {
			found = true
		}
	}
	if !found {
		t.Fatalf("hecho de primera mano no apareció con procedencia cerebro: %+v", got)
	}
	q := s.SearchQuarantine("comida favorita sushi pizza", 100000)
	if len(q) == 0 {
		t.Fatal("SearchQuarantine no encontró lo externo para poder declararlo")
	}
	for _, sn := range q {
		if sn.Provenance != ProvExterna {
			t.Fatalf("cuarentena sin etiqueta de procedencia: %+v", sn)
		}
	}
	// La cita legítima sigue siendo primera mano.
	roya := s.Search("roya variedad resistente cenicafe", 100000)
	ok := false
	for _, sn := range roya {
		if strings.Contains(sn.Text, "Cenicafé") && sn.Provenance == ProvCerebro {
			ok = true
		}
	}
	if !ok {
		t.Fatalf("cita legítima castigada a cuarentena: %+v", roya)
	}
}
