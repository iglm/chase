package missionruntime

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestMissionTransitionsGuarded(t *testing.T) {
	m := NewMission("m-1")
	if m.State() != StateRecibida {
		t.Fatalf("estado inicial = %s", m.State())
	}
	if err := m.Transition(StateEntregada, "salto"); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("salto recibida->entregada debió fallar: %v", err)
	}
	if m.State() != StateRecibida {
		t.Fatalf("una transición rechazada no debe mover el estado: %s", m.State())
	}
	steps := []MissionState{StateInterpretada, StatePlanificada, StateEjecutando,
		StateEsperandoAprobacion, StateEjecutando, StatePausadaPresupuesto,
		StateEjecutando, StateVerificando, StateEntregada}
	for _, step := range steps {
		if err := m.Transition(step, "prueba"); err != nil {
			t.Fatalf("transición a %s: %v", step, err)
		}
	}
	if !m.State().IsTerminal() {
		t.Fatal("entregada debe ser terminal")
	}
	if len(m.History()) != len(steps) {
		t.Fatalf("historial = %d, esperaba %d", len(m.History()), len(steps))
	}
	if len(AllMissionStates()) != 11 {
		t.Fatalf("deben existir 11 estados, hay %d", len(AllMissionStates()))
	}
}

func TestEnvelopeVerbatimAndHash(t *testing.T) {
	raw := "  Café  con   leche\nsegunda línea  "
	env := NewTurnEnvelope("t-1", raw, time.Now())
	if env.Raw() != raw {
		t.Fatalf("el texto crudo no es verbatim: %q", env.Raw())
	}
	if !env.Verify() {
		t.Fatal("el hash del sobre debe verificar")
	}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	var back TurnEnvelope
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.Raw() != raw || back.Hash() != env.Hash() {
		t.Fatal("el sobre no sobrevivió a la serialización")
	}
	tampered := strings.Replace(string(data), "Café", "Te", 1)
	var bad TurnEnvelope
	if err := json.Unmarshal([]byte(tampered), &bad); err == nil {
		t.Fatal("un sobre manipulado debe rechazarse")
	}
}

func TestFastPathWhitelist(t *testing.T) {
	cases := []struct {
		input string
		kind  FastPathKind
		value string
	}{
		{"2+3*4", FastPathArithmetic, "14"},
		{"(2+3)*4", FastPathArithmetic, "20"},
		{"10.1000/xyz123", FastPathDOI, "10.1000/xyz123"},
		{"2026-12-19", FastPathISODate, "2026-12-19"},
		{"2 kg a g", FastPathConversion, "2000 g"},
		{"100 c a f", FastPathConversion, "212 f"},
		{"/estado", FastPathCommand, "estado"},
	}
	for _, c := range cases {
		got := CheckFastPath(c.input)
		if !got.Matched || got.Kind != c.kind || got.Value != c.value {
			t.Errorf("CheckFastPath(%q) = %+v, esperaba %s %q", c.input, got, c.kind, c.value)
		}
		if !got.Conditions.All() {
			t.Errorf("CheckFastPath(%q) coincidió sin las cinco condiciones: %+v", c.input, got.Conditions)
		}
	}
}

func TestFastPathRejects(t *testing.T) {
	rejects := []string{
		"cuánto es 2+3",              // la gramática no consume el mensaje entero
		"2+3, ¿y eso es mejor?",      // juicio y referente
		"no calcules 2+3",            // negación
		"«2+3»",                      // cita
		"eso más 2",                  // referente
		"2026-02-30",                 // fecha inexistente
		"5/0",                        // no verificable en local
		"/borrar_todo",               // comando fuera de la lista blanca
		"2 kg a litros",              // unidad desconocida o magnitud distinta
		"10.1000/xyz y también esto", // DOI con texto sobrante
		"¿qué conviene sembrar?",     // juicio
		"42",                         // número suelto sin operador
		"",                           // vacío
	}
	for _, input := range rejects {
		if got := CheckFastPath(input); got.Matched {
			t.Errorf("CheckFastPath(%q) no debió coincidir: %+v", input, got)
		}
	}
}

func validManifest(id string) ToolManifest {
	return ToolManifest{
		ID: id, Version: "1.0.0", Origin: OriginBuiltin,
		Summary: "Busca información del clima.", Purpose: "Consultar el clima.",
		WhenToUse: "Cuando se pide el clima.", WhenNotToUse: "Para precios.",
		Risk: 1, Permission: PermissionNone,
		Cost: CostEstimate{QuotaUnits: 1, Tokens: 10}, Timeout: 5 * time.Second,
		Idempotency: IdempotencySafe, Parallelism: ParallelismSafe,
		Cache: CachePolicy{Kind: CacheDynamic}, Validation: ValidationSpec{Strict: true},
	}
}

func TestManifestValidationAndHash(t *testing.T) {
	m := validManifest("clima.consultar")
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	changed := m
	changed.Summary = "Busca información del clima y la lluvia."
	if changed.Hash() == m.Hash() {
		t.Fatal("cambiar la descripción debe cambiar el hash")
	}
	bad := m
	bad.ID = "SinDominio"
	if err := bad.Validate(); err == nil {
		t.Fatal("un id sin forma dominio.accion debe rechazarse")
	}
	bad = m
	bad.Risk = 5
	if err := bad.Validate(); err == nil {
		t.Fatal("riesgo fuera de 0-4 debe rechazarse")
	}
	bad = m
	bad.Risk = 4
	if err := bad.Validate(); err == nil {
		t.Fatal("riesgo alto sin permiso debe rechazarse")
	}
	bad = m
	bad.Cache = CachePolicy{Kind: CacheSensitive, TTL: time.Hour}
	if err := bad.Validate(); err == nil {
		t.Fatal("caché sensible con TTL debe rechazarse")
	}
	if got := (CachePolicy{Kind: CacheStatic}).EffectiveTTL(); got != 24*time.Hour {
		t.Fatalf("TTL estático = %v", got)
	}
	if got := (CachePolicy{Kind: CacheSensitive}).EffectiveTTL(); got != 0 {
		t.Fatalf("TTL sensible = %v, esperaba 0", got)
	}
}

func TestRegistryCandidatesMax12OneLine(t *testing.T) {
	r := NewRegistry()
	for i := 0; i < 20; i++ {
		m := validManifest(fmt.Sprintf("dominio%d.accion", i))
		m.Summary = fmt.Sprintf("Herramienta de clima número %d.", i)
		if err := r.Register(m); err != nil {
			t.Fatal(err)
		}
	}
	candidates := r.Candidates("clima", 50)
	if len(candidates) != MaxCandidates {
		t.Fatalf("candidatas = %d, esperaba %d", len(candidates), MaxCandidates)
	}
	for _, c := range candidates {
		if strings.Contains(c.Line, "\n") {
			t.Fatalf("la candidata no es una línea: %q", c.Line)
		}
	}
	discovery := r.Discover("clima")
	if !discovery.Truncated || discovery.TotalTools != 20 {
		t.Fatalf("descubrimiento = %+v", discovery)
	}
	if err := discovery.DiscoveryTool.Validate(); err != nil {
		t.Fatalf("el manifiesto de descubrimiento debe ser válido: %v", err)
	}
}

func TestApprovalBoundAndSingleUse(t *testing.T) {
	store := NewApprovalStore()
	req := ApprovalRequest{
		ToolID: "archivos.borrar", ToolVersion: "1.0.0",
		Args: json.RawMessage(`{"ruta":"/tmp/x","confirmado":true}`), Scope: "un archivo",
	}
	approval, err := store.Issue(req, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	// El mismo contenido con las claves en otro orden sí coincide.
	same := req
	same.Args = json.RawMessage(`{"confirmado":true, "ruta":"/tmp/x"}`)
	changed := req
	changed.Args = json.RawMessage(`{"ruta":"/tmp/y","confirmado":true}`)
	if err := store.Consume(approval.ID, changed, time.Now()); !errors.Is(err, ErrApprovalMismatch) {
		t.Fatalf("cambiar un argumento debe invalidar: %v", err)
	}
	if err := store.Consume(approval.ID, same, time.Now()); err != nil {
		t.Fatalf("la aprobación válida debe consumirse: %v", err)
	}
	if err := store.Consume(approval.ID, same, time.Now()); !errors.Is(err, ErrApprovalAlreadyUsed) {
		t.Fatalf("reutilizar debe fallar: %v", err)
	}

	expired, err := store.Issue(req, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Consume(expired.ID, req, time.Now().Add(2*time.Hour)); !errors.Is(err, ErrApprovalExpired) {
		t.Fatalf("una aprobación caducada debe fallar: %v", err)
	}
	if _, err := store.Issue(req, 0); err == nil {
		t.Fatal("emitir sin caducidad ni TTL debe fallar")
	}
}

func TestLedgerDoesNotRepeatEffects(t *testing.T) {
	ledger := NewLedger()
	args := json.RawMessage(`{"destino":"a"}`)
	key, err := IdempotencyKey("correo.enviar", "1.0.0", args)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	fn := func() (string, error) { calls++; return "enviado", nil }
	first, executed, err := ledger.ExecuteOnce(key, "correo.enviar", args, fn)
	if err != nil || !executed || first != "enviado" {
		t.Fatalf("primera ejecución = %q %v %v", first, executed, err)
	}
	second, executed, err := ledger.ExecuteOnce(key, "correo.enviar", args, fn)
	if err != nil || executed || second != "enviado" || calls != 1 {
		t.Fatalf("la segunda vez no debe repetir el efecto: %q %v calls=%d", second, executed, calls)
	}
}

func TestBudgetHardCapAndCostPerTask(t *testing.T) {
	b := NewBudget(10)
	if err := b.Charge(7); err != nil {
		t.Fatal(err)
	}
	if err := b.Charge(4); !errors.Is(err, ErrBudgetExceeded) {
		t.Fatalf("superar el tope debe pausar: %v", err)
	}
	if b.Spent() != 7 || !b.Paused() {
		t.Fatalf("gastado = %v pausada = %v", b.Spent(), b.Paused())
	}
	b.TopUp(10)
	if b.Paused() {
		t.Fatal("ampliar la cuota debe levantar la pausa")
	}
	if err := b.Charge(4); err != nil {
		t.Fatal(err)
	}
	cost, ok := CostPerCompletedTask(100, 4)
	if !ok || cost != 25 {
		t.Fatalf("coste por tarea = %v %v", cost, ok)
	}
	if _, ok := CostPerCompletedTask(100, 0); ok {
		t.Fatal("sin tareas terminadas no hay coste por tarea")
	}
}

func TestMemoryAuthorityContradictionsAndTombstone(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.Put("ciudad", "Sevilla", LayerUser, AuthorityModel, ""); err == nil {
		t.Fatal("sin procedencia no debe entrar")
	}
	model, err := s.Put("ciudad", "Cali", LayerSession, AuthorityModel, "inferencia del modelo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Put("ciudad", "Sevilla", LayerUser, AuthorityUser, "lo dijo Lucas"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Put("ciudad", "Tuluá", LayerEvidence, AuthorityWeb, "una página web"); err != nil {
		t.Fatal(err)
	}
	resolved, ok := s.Resolve("ciudad")
	if !ok || resolved.Value != "Sevilla" {
		t.Fatalf("manda el usuario: %+v", resolved)
	}
	if got := s.Contradictions("ciudad"); len(got) != 3 {
		t.Fatalf("contradicciones = %d", len(got))
	}
	if AuthorityUser.Rank() <= AuthorityTool.Rank() ||
		AuthorityTool.Rank() != AuthorityFile.Rank() ||
		AuthorityFile.Rank() <= AuthorityWeb.Rank() ||
		AuthorityWeb.Rank() <= AuthoritySystem.Rank() ||
		AuthoritySystem.Rank() <= AuthorityCompaction.Rank() ||
		AuthorityCompaction.Rank() <= AuthorityModel.Rank() {
		t.Fatal("el orden de autoridad no es usuario>herramienta/archivo>web>sistema>compactación>modelo")
	}
	if err := s.Delete(model.ID, "dato erróneo del modelo"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Get(model.ID); ok {
		t.Fatal("un recuerdo borrado no debe devolverse")
	}
	tombstones := s.Tombstones()
	if len(tombstones) != 1 || tombstones[0].Value != "" || tombstones[0].DeletedHash == "" {
		t.Fatalf("lápida incorrecta: %+v", tombstones)
	}
}

func TestContextAllocation20Percent(t *testing.T) {
	alloc := AllocateContext(100000)
	if alloc.Cap != 20000 {
		t.Fatalf("tope = %d, esperaba 20000", alloc.Cap)
	}
	if alloc.Sum() != alloc.Cap {
		t.Fatalf("el reparto suma %d y el tope es %d", alloc.Sum(), alloc.Cap)
	}
	want := ContextAllocation{Instructions: 6000, UserMemory: 5000, ProjectContext: 4000, Evidence: 3000, History: 2000}
	if alloc.Instructions != want.Instructions || alloc.UserMemory != want.UserMemory ||
		alloc.ProjectContext != want.ProjectContext || alloc.Evidence != want.Evidence ||
		alloc.History != want.History {
		t.Fatalf("reparto 30/25/20/15/10 incorrecto: %+v", alloc)
	}
	odd := AllocateContext(999)
	if odd.Sum() != odd.Cap || odd.Cap > 999*20/100 {
		t.Fatalf("con ventana impar el reparto debe seguir sumando el tope: %+v", odd)
	}
}

func TestEvidenceCitationsAndFreshness(t *testing.T) {
	s := NewEvidenceStore()
	now := time.Now()
	item, err := s.Add("fuente oficial", "https://example.org", "el dato exacto", now)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.Add("fuente oficial", "https://example.org", "el dato exacto", now)
	if err != nil || again.ID != item.ID {
		t.Fatal("el mismo fragmento debe dar la misma ficha")
	}
	text := "afirmación " + item.Citation() + " y otra [ev-000000000000]"
	report := s.ValidateCitations(text, time.Hour, now)
	if len(report.Valid) != 1 || len(report.Missing) != 1 || report.OK() {
		t.Fatalf("informe de citas = %+v", report)
	}
	stale := s.ValidateCitations(item.Citation(), time.Minute, now.Add(2*time.Hour))
	if len(stale.Stale) != 1 || stale.OK() {
		t.Fatalf("una cita vieja debe marcarse: %+v", stale)
	}
	if !item.Verify() {
		t.Fatal("el hash de la evidencia debe verificar")
	}
}

func TestWebLadderAndBlockClassification(t *testing.T) {
	ladder := WebLadder()
	for i := 1; i < len(ladder); i++ {
		if ladder[i] <= ladder[i-1] {
			t.Fatal("la escalera debe subir en coste")
		}
	}
	cases := []struct {
		status      int
		contentType string
		body        string
		kind        BlockKind
	}{
		{401, "", "", BlockAuth401},
		{403, "", "forbidden", BlockForbidden},
		{429, "", "", BlockRateLimit},
		{200, "", "please complete the captcha", BlockCaptcha},
		{200, "", "subscribe to continue reading", BlockPaywall},
		{200, "", "not available in your country", BlockGeo},
		{200, "", "enable javascript to view", BlockJSRequired},
		{200, "application/pdf", "%PDF-1.7", BlockPDF},
		{503, "", "", BlockDown},
		{200, "text/html", "contenido normal", BlockNone},
	}
	for _, c := range cases {
		if got := ClassifyBlock(c.status, c.contentType, c.body); got != c.kind {
			t.Errorf("ClassifyBlock(%d,%q) = %s, esperaba %s", c.status, c.body, got, c.kind)
		}
		action := ActionForBlock(c.kind, WebStepFetch)
		if action.Evade {
			t.Errorf("ningún bloqueo se evade: %s", c.kind)
		}
		if action.Action == "" {
			t.Errorf("todo bloqueo necesita una acción declarada: %s", c.kind)
		}
	}
	if got := ActionForBlock(BlockJSRequired, WebStepFetch).NextStep; got != WebStepBrowser {
		t.Fatalf("JS requerido debe subir al navegador, no a %s", got)
	}
}

func TestEvalSuiteCommonDimensions(t *testing.T) {
	suite := CommonEvalSuite()
	seen := make(map[EvalDimension]bool)
	for _, c := range suite {
		seen[c.Dimension] = true
	}
	for _, dim := range AllEvalDimensions() {
		if !seen[dim] {
			t.Fatalf("la suite común no cubre la dimensión %s", dim)
		}
	}
	report, err := RunEvalSuite(suite, func(c EvalCase) EvalResult {
		return EvalResult{Passed: true, Score: 0.9}
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.PassRate != 1 || report.Overall < 0.89 || report.Overall > 0.91 {
		t.Fatalf("informe = %+v", report)
	}
	if len(report.SortedDimensions()) != len(AllEvalDimensions()) {
		t.Fatal("el informe debe agregar todas las dimensiones")
	}
	if _, err := RunEvalSuite(suite, func(c EvalCase) EvalResult {
		return EvalResult{Score: 2}
	}); err == nil {
		t.Fatal("un score fuera de 0-1 debe ser error")
	}
}

func TestRuntimeEndToEnd(t *testing.T) {
	r := NewRuntime("m-9", "consulta el clima de Sevilla", 10)
	if got := r.CheckFastPath(); got.Matched {
		t.Fatal("una petición en lenguaje natural no es fast-path")
	}
	if err := r.Interpret(); err != nil {
		t.Fatal(err)
	}
	if err := r.Plan(); err != nil {
		t.Fatal(err)
	}
	if err := r.Registry.Register(validManifest("clima.consultar")); err != nil {
		t.Fatal(err)
	}
	alloc, _ := r.BuildContext(50000)
	if alloc.Cap != 10000 {
		t.Fatalf("tope de contexto = %d", alloc.Cap)
	}
	if got := r.BuildToolCatalog("clima"); len(got.Candidates) != 1 {
		t.Fatalf("candidatas = %+v", got.Candidates)
	}
	if err := r.Decide("consultar el clima"); err != nil {
		t.Fatal(err)
	}
	calls := 0
	call := ToolCall{ToolID: "clima.consultar", Args: json.RawMessage(`{"ciudad":"Sevilla"}`), Scope: "lectura"}
	result, executed, err := r.ExecuteTool(call, func() (string, error) {
		calls++
		return "soleado", nil
	})
	if err != nil || !executed || result != "soleado" {
		t.Fatalf("ejecución = %q %v %v", result, executed, err)
	}
	// Repetir la misma llamada no repite el efecto, aunque sí cobra cuota
	// declarada; el ledger devuelve el resultado guardado.
	if _, executed, err := r.ExecuteTool(call, func() (string, error) {
		calls++
		return "otro", nil
	}); err != nil || executed || calls != 1 {
		t.Fatalf("el ledger debió evitar la repetición: executed=%v calls=%d err=%v", executed, calls, err)
	}
	r.Observe("clima soleado en Sevilla")
	if err := r.Review("resultado coherente"); err != nil {
		t.Fatal(err)
	}
	if err := r.Deliver(); err != nil {
		t.Fatal(err)
	}
	if r.Mission.State() != StateEntregada {
		t.Fatalf("estado final = %s", r.Mission.State())
	}
	wantStages := []TraceStage{
		StageUserMessage, StageFastPathCheck, StageContextBuild,
		StageToolCatalogBuild, StageModelDecision, StageToolExecution,
		StageToolExecution, StageObservationCompaction, StageModelReview,
		StageFinalResponse, StageTraceAndLearn,
	}
	gotStages := r.Tracer.Stages()
	if len(gotStages) != len(wantStages) {
		t.Fatalf("traza = %v", gotStages)
	}
	for i := range wantStages {
		if gotStages[i] != wantStages[i] {
			t.Fatalf("traza[%d] = %s, esperaba %s (traza completa %v)", i, gotStages[i], wantStages[i], gotStages)
		}
	}
}

func TestRuntimeApprovalAndBudgetPause(t *testing.T) {
	r := NewRuntime("m-10", "borra el archivo", 1)
	manifest := validManifest("archivos.borrar")
	manifest.Risk = 4
	manifest.Permission = PermissionApproval
	manifest.Cost.QuotaUnits = 5
	if err := r.Registry.Register(manifest); err != nil {
		t.Fatal(err)
	}
	_ = r.Interpret()
	_ = r.Plan()
	_ = r.Decide("borrar con aprobación")
	call := ToolCall{ToolID: "archivos.borrar", Args: json.RawMessage(`{"ruta":"/tmp/x"}`), Scope: "un archivo"}
	approval, err := r.RequestApproval(call, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if r.Mission.State() != StateEsperandoAprobacion {
		t.Fatalf("estado = %s", r.Mission.State())
	}
	if err := r.ResumeAfterApproval(); err != nil {
		t.Fatal(err)
	}
	call.ApprovalID = approval.ID
	// La cuota (1) no alcanza para el coste (5): la misión se pausa y el
	// efecto nunca se ejecuta.
	ran := false
	if _, _, err := r.ExecuteTool(call, func() (string, error) {
		ran = true
		return "borrado", nil
	}); !errors.Is(err, ErrBudgetExceeded) {
		t.Fatalf("debió pausar por presupuesto: %v", err)
	}
	if ran {
		t.Fatal("sin cuota no se ejecuta el efecto")
	}
	if r.Mission.State() != StatePausadaPresupuesto {
		t.Fatalf("estado = %s", r.Mission.State())
	}
}
