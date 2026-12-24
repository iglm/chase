package model

// Pruebas M-450 carril B: los auxiliares con contexto propagan
// la cancelación del llamador hasta la petición HTTP (el
// servidor simulado la ve) y el plazo del slot acota la llamada
// aunque el llamador no ponga plazo propio. Antes AskAux iba
// con context.Background() sin aplicar slot.Timeout y el resto
// derivaba de Background: cancelar el turno no cancelaba nada.

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// servidorColgado nunca responde: avisa por arrancado la ruta
// que llegó y espera a que el cliente cancele la petición,
// avisando por cancelado. Si la cancelación no se propaga, la
// prueba vence por su propio límite y lo declara.
func servidorColgado(t *testing.T) (srv *httptest.Server, arrancado, cancelado chan string) {
	t.Helper()
	arrancado = make(chan string, 4)
	cancelado = make(chan string, 4)
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Consumir el cuerpo activa la lectura de fondo con la
		// que net/http detecta el cierre de la conexión; sin
		// esto el servidor no ve la cancelación del cliente.
		_, _ = io.Copy(io.Discard, r.Body)
		arrancado <- r.URL.Path
		<-r.Context().Done()
		cancelado <- r.URL.Path
	}))
	t.Cleanup(func() {
		srv.CloseClientConnections()
		srv.Close()
	})
	return srv, arrancado, cancelado
}

func clienteAuxColgado(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	clearAuxEnv(t)
	for _, class := range AuxClasses() {
		t.Setenv(auxEnv(class)+"_TIMEOUT_SECONDS", "")
	}
	t.Setenv("CHASE_MODEL_DECISION", "dec-1")
	t.Setenv("CHASE_MODEL_EMBEDDINGS", "emb-1")
	t.Setenv("CHASE_MODEL_SPEECH", "tts-1")
	t.Setenv("CHASE_MODEL_IMAGE", "img-1")
	t.Setenv("CHASE_MODEL_RERANK", "rr-1")
	t.Setenv("CHASE_MODEL_VIDEO_GENERATION", "vid-1")
	return &Client{BaseURL: srv.URL + "/v1", APIKey: "k", Cheap: "daily"}
}

func TestAuxContextCancelacionPropagaAlServidor(t *testing.T) {
	casos := []struct {
		nombre string
		ruta   string
		sinRR  bool // rerank local vía chat: sin slot dedicado
		llamar func(ctx context.Context, c *Client) error
	}{
		{"AskAuxContext", "/v1/chat/completions", false, func(ctx context.Context, c *Client) error {
			_, _, _, err := c.AskAuxContext(ctx, AuxDecision, "", "¿sí o no?", 10)
			return err
		}},
		{"DecideContext", "/v1/decisions", false, func(ctx context.Context, c *Client) error {
			_, _, _, err := c.DecideContext(ctx, "café", map[string]DecisionQuestion{
				"categoria": {Type: "choice", Instructions: "¿Categoría?"},
			})
			return err
		}},
		{"EmbedContext", "/v1/embeddings", false, func(ctx context.Context, c *Client) error {
			_, _, err := c.EmbedContext(ctx, []string{"café"})
			return err
		}},
		{"SpeechContext", "/v1/audio/speech", false, func(ctx context.Context, c *Client) error {
			_, _, err := c.SpeechContext(ctx, "hola", "")
			return err
		}},
		{"GenerateImageContext", "/v1/images/generations", false, func(ctx context.Context, c *Client) error {
			_, err := c.GenerateImageContext(ctx, "un shih tzu")
			return err
		}},
		{"RerankContext dedicado", "/v1/rerank", false, func(ctx context.Context, c *Client) error {
			_, _, err := c.RerankContext(ctx, "café", []string{"té", "café pergamino"})
			return err
		}},
		{"RerankContext local vía chat", "/v1/chat/completions", true, func(ctx context.Context, c *Client) error {
			_, _, err := c.RerankContext(ctx, "café", []string{"té", "café pergamino"})
			return err
		}},
		{"GenerateVideoContext", "/v1/videos", false, func(ctx context.Context, c *Client) error {
			_, err := c.GenerateVideoContext(ctx, "un cafetal")
			return err
		}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			srv, arrancado, cancelado := servidorColgado(t)
			c := clienteAuxColgado(t, srv)
			if caso.sinRR {
				t.Setenv("CHASE_MODEL_RERANK", "")
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			hecho := make(chan error, 1)
			go func() { hecho <- caso.llamar(ctx, c) }()
			select {
			case ruta := <-arrancado:
				if ruta != caso.ruta {
					t.Fatalf("ruta = %s, esperaba %s", ruta, caso.ruta)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("la petición nunca llegó al servidor simulado")
			}
			cancel()
			select {
			case err := <-hecho:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("error = %v, esperaba context.Canceled", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("la llamada no volvió tras cancelar el contexto")
			}
			select {
			case ruta := <-cancelado:
				if ruta != caso.ruta {
					t.Fatalf("cancelación vista en %s, esperaba %s", ruta, caso.ruta)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("el servidor no vio la cancelación: no se propagó a la petición")
			}
		})
	}
}

func TestAuxSlotTimeoutAcotaSinPlazoDelLlamador(t *testing.T) {
	// El plazo del slot (mínimo configurable: 1 s) acota la
	// llamada aunque se use la envoltura sin contexto. La ruta
	// chat (AskAux) es la regresión del hallazgo: antes no
	// aplicaba slot.Timeout y el techo real era el cliente
	// HTTP compartido de 60 s.
	srv, _, _ := servidorColgado(t)
	c := clienteAuxColgado(t, srv)
	t.Setenv("CHASE_MODEL_DECISION_TIMEOUT_SECONDS", "1")
	t.Setenv("CHASE_MODEL_EMBEDDINGS_TIMEOUT_SECONDS", "1")

	inicio := time.Now()
	_, _, _, err := c.AskAux(AuxDecision, "", "¿sí o no?", 10)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("AskAux error = %v, esperaba context.DeadlineExceeded del slot", err)
	}
	if d := time.Since(inicio); d < 900*time.Millisecond || d > 4*time.Second {
		t.Fatalf("AskAux tardó %v, esperaba el plazo del slot (~1 s)", d)
	}

	inicio = time.Now()
	_, _, err = c.Embed([]string{"café"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Embed error = %v, esperaba context.DeadlineExceeded del slot", err)
	}
	if d := time.Since(inicio); d < 900*time.Millisecond || d > 4*time.Second {
		t.Fatalf("Embed tardó %v, esperaba el plazo del slot (~1 s)", d)
	}
}

func TestAuxContextYaVencidoNoLlama(t *testing.T) {
	// Un contexto ya cancelado no gasta llamada: ni siquiera
	// llega al servidor.
	srv, arrancado, _ := servidorColgado(t)
	c := clienteAuxColgado(t, srv)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, _, err := c.AskAuxContext(ctx, AuxDecision, "", "¿sí?", 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("AskAuxContext vencido: %v", err)
	}
	if _, _, err := c.EmbedContext(ctx, []string{"café"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("EmbedContext vencido: %v", err)
	}
	select {
	case ruta := <-arrancado:
		t.Fatalf("llegó una petición (%s) con el contexto ya vencido", ruta)
	default:
	}
	// Y un ctx nil se trata como fondo, no tumba el proceso:
	// con el servidor colgado rige el plazo del slot, así que
	// solo se comprueba que arranca y se puede cancelar por
	// plazo corto del slot en la prueba anterior; aquí basta
	// que auxCtx(nil) no sea nil.
	if ctxNil, cancelNil := auxCtx(nil, AuxSlot{}); ctxNil == nil || cancelNil == nil {
		t.Fatal("auxCtx(nil) debe dar fondo utilizable")
	} else {
		cancelNil()
	}
}
