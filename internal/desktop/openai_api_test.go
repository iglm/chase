package desktop

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func oaCall(t *testing.T, s *Server, method, path, body, bearer, remote string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = "127.0.0.1:8765"
	req.RemoteAddr = remote
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestOpenAIAPIChatModelsYUsage(t *testing.T) {
	s := newTestServer(t)
	s.AgentAPIToken = "token-de-prueba"
	body := `{"model":"chase","user":"plataforma-1","messages":[{"role":"user","content":"convierte 2 cargas a kilos"}]}`
	rec := oaCall(t, s, "POST", "/v1/chat/completions", body, "token-de-prueba", "203.0.113.9:40000")
	if rec.Code != 200 {
		t.Fatalf("chat: %d %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		ID      string `json:"id"`
		Object  string `json:"object"`
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Object != "chat.completion" || resp.Model != "chase" ||
		len(resp.Choices) != 1 || !strings.Contains(resp.Choices[0].Message.Content, "250") ||
		resp.Choices[0].FinishReason != "stop" || !strings.HasPrefix(resp.ID, "chatcmpl-") {
		t.Fatalf("respuesta no OpenAI: %+v", resp)
	}
	// Segundo turno misma sesión (user): hilo persistente.
	rec = oaCall(t, s, "POST", "/v1/chat/completions",
		`{"model":"chase","user":"plataforma-1","messages":[{"role":"user","content":"¿de qué hablamos?"}]}`,
		"token-de-prueba", "203.0.113.9:40000")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "cargas") {
		t.Fatalf("hilo por user no persistió: %d %s", rec.Code, rec.Body.String())
	}
	// Models.
	rec = oaCall(t, s, "GET", "/v1/models", "", "token-de-prueba", "203.0.113.9:40000")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), `"chase-strong"`) {
		t.Fatalf("models: %d %s", rec.Code, rec.Body.String())
	}
}

func TestOpenAIAPIAuth(t *testing.T) {
	s := newTestServer(t)
	s.AgentAPIToken = "token-de-prueba"
	body := `{"messages":[{"role":"user","content":"hola"}]}`
	if rec := oaCall(t, s, "POST", "/v1/chat/completions", body, "", "127.0.0.1:40000"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sin bearer con token configurado: %d", rec.Code)
	}
	if rec := oaCall(t, s, "POST", "/v1/chat/completions", body, "otro", "127.0.0.1:40000"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bearer malo: %d", rec.Code)
	}
	// Sin token configurado: loopback sí, remoto no.
	s.AgentAPIToken = ""
	if rec := oaCall(t, s, "GET", "/v1/models", "", "", "127.0.0.1:40000"); rec.Code != 200 {
		t.Fatalf("loopback sin token: %d %s", rec.Code, rec.Body.String())
	}
	if rec := oaCall(t, s, "GET", "/v1/models", "", "", "203.0.113.9:40000"); rec.Code != http.StatusForbidden {
		t.Fatalf("remoto sin token: %d", rec.Code)
	}
}

func TestOpenAIAPIStreamingSSE(t *testing.T) {
	s := newTestServer(t)
	s.AgentAPIToken = ""
	rec := oaCall(t, s, "POST", "/v1/chat/completions",
		`{"model":"chase","stream":true,"messages":[{"role":"user","content":"convierte 2 cargas a kilos"}]}`,
		"", "127.0.0.1:40000")
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("stream: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	out := rec.Body.String()
	if !strings.Contains(out, "chat.completion.chunk") || !strings.Contains(out, "250") ||
		!strings.HasSuffix(strings.TrimSpace(out), "data: [DONE]") {
		t.Fatalf("SSE incompleto: %s", out)
	}
}

// API estricta: modelo inválido 400 y ruta inválida 404, ambos
// JSON forma OpenAI (error.message/type/param/code), nunca texto
// plano ni la página del desktop.
func TestOpenAIAPIEstrictaModeloYRuta(t *testing.T) {
	s := newTestServer(t)
	s.AgentAPIToken = "token-de-prueba"
	rec := oaCall(t, s, "POST", "/v1/chat/completions",
		`{"model":"gpt-inexistente","messages":[{"role":"user","content":"hola"}]}`,
		"token-de-prueba", "203.0.113.9:40000")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("modelo inválido: %d %s", rec.Code, rec.Body.String())
	}
	var errResp struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
			Param   string `json:"param"`
			Code    string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil ||
		errResp.Error.Type != "invalid_request_error" ||
		errResp.Error.Param != "model" || errResp.Error.Code != "model_not_found" ||
		!strings.Contains(errResp.Error.Message, "gpt-inexistente") {
		t.Fatalf("error 400 no OpenAI: %s", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("400 content-type: %s", ct)
	}
	// chase-strong sigue válido; chase también.
	for _, m := range []string{"chase", "chase-strong", ""} {
		rec = oaCall(t, s, "POST", "/v1/chat/completions",
			`{"model":"`+m+`","messages":[{"role":"user","content":"convierte 2 cargas a kilos"}]}`,
			"token-de-prueba", "203.0.113.9:40000")
		if rec.Code != 200 {
			t.Fatalf("modelo válido %q: %d %s", m, rec.Code, rec.Body.String())
		}
	}
	// Ruta inválida: 404 JSON con token y también sin token en
	// loopback; jamás HTML del desktop.
	for _, tc := range []struct{ path, bearer, remote string }{
		{"/v1/embeddings", "token-de-prueba", "203.0.113.9:40000"},
		{"/v1/chat", "token-de-prueba", "203.0.113.9:40000"},
		{"/v1", "token-de-prueba", "203.0.113.9:40000"},
		{"/v1/no-existe", "", "127.0.0.1:40000"},
	} {
		rec = oaCall(t, s, "GET", tc.path, "", tc.bearer, tc.remote)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("ruta %s: %d %s", tc.path, rec.Code, rec.Body.String())
		}
		errResp.Error.Code = ""
		if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil ||
			errResp.Error.Code != "not_found" ||
			strings.Contains(rec.Body.String(), "<html") {
			t.Fatalf("404 no JSON OpenAI en %s: %s", tc.path, rec.Body.String())
		}
	}
}

// /api del dueño: arranca si no corre, detecta si ya corre.
func TestStartAgentAPIArrancaYDetecta(t *testing.T) {
	s := newTestServer(t)
	// Puerto libre real: el fijo 18799 puede estar ocupado por
	// otro proceso de la máquina y el sondeo lo daría por bueno.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	already, err := StartAgentAPI(s.Agent, "token-arranque", addr)
	if err != nil || already {
		t.Fatalf("primer arranque: already=%v err=%v", already, err)
	}
	already, err = StartAgentAPI(s.Agent, "token-arranque", addr)
	if err != nil || !already {
		t.Fatalf("segundo debe detectar corriendo: already=%v err=%v", already, err)
	}
	if ProbeAgentAPI(addr, "token-malo") {
		t.Fatal("sondeo con token malo no debe dar por buena la API")
	}
}

// B4 (M-398): Bearer estricto — el token pelado sin prefijo, con
// doble espacio o con otro esquema no autentica aunque coincida.
func TestOpenAIAPIBearerEstricto(t *testing.T) {
	s := newTestServer(t)
	s.AgentAPIToken = "token-de-prueba"
	for _, auth := range []string{"token-de-prueba", "Bearer  token-de-prueba", "bearer token-de-prueba", "Basic token-de-prueba", "Bearer token-de-prueba extra"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/v1/models", nil)
		req.Host = "127.0.0.1:8765"
		req.RemoteAddr = "203.0.113.9:40000"
		req.Header.Set("Authorization", auth)
		s.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("Authorization %q debía dar 401, dio %d", auth, rec.Code)
		}
	}
	if rec := oaCall(t, s, "GET", "/v1/models", "", "token-de-prueba", "203.0.113.9:40000"); rec.Code != 200 {
		t.Fatalf("Bearer correcto debía pasar: %d", rec.Code)
	}
}

// B4 (M-398): si el cliente se desconecta, el stream se corta y
// no emite el [DONE] a un socket muerto.
func TestStreamChatDesconexion(t *testing.T) {
	s := newTestServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rec := httptest.NewRecorder()
	s.streamChat(ctx, rec, "chatcmpl-x", 1, "chase", "respuesta que ya nadie escucha")
	if strings.Contains(rec.Body.String(), "[DONE]") || strings.Contains(rec.Body.String(), "respuesta") {
		t.Fatalf("stream con cliente desconectado no debe emitir: %q", rec.Body.String())
	}
	// Y StopAgentAPI desregistra: no queda servidor huérfano.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	if _, err := StartAgentAPI(s.Agent, "token-fuga", addr); err != nil {
		t.Fatal(err)
	}
	if !StopAgentAPI(addr) {
		t.Fatal("StopAgentAPI debía encontrar la API arrancada")
	}
	agentAPIMu.Lock()
	_, queda := agentAPIServers[addr]
	agentAPIMu.Unlock()
	if queda {
		t.Fatal("la API parada sigue registrada (fuga)")
	}
	if ProbeAgentAPI(addr, "token-fuga") {
		t.Fatal("la API parada sigue respondiendo (listener huérfano)")
	}
}
