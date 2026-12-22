package telegram

// Integración Fase 2: Telegram sobre el inbox/outbox durable.
//
// Contrato: cada update se encola en el WAL (fsync) ANTES de
// guardar el offset y antes de procesarlo; la deduplicación por
// canal+update_id hace que una re-entrega de Telegram no se
// procese dos veces. Al reiniciar, los pendientes del inbox se
// reprocesan y los trozos del outbox no entregados se reenvían.
// Ventana residual cerrada por el Frente B: cada trozo se
// asienta en el WAL de efectos antes de enviarse; un corte entre
// el envío aceptado y MarkDelivered deja el trozo incierto en
// cuarentena y el replay no lo reenvía a ciegas (antes podía
// repetirse). Sin WAL disponible se declara al-menos-una-vez.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/inbox"
)

var turnSeq atomic.Uint64

// openInbox abre el almacén junto al offset. Sin ruta de offset no
// hay disco durable: se sigue como antes y se declara en el log.
func (b *Bot) openInbox() {
	dir := b.cfg.InboxDir
	if dir == "" && b.cfg.OffsetPath != "" {
		dir = filepath.Join(filepath.Dir(b.cfg.OffsetPath), "telegram-inbox")
	}
	if dir == "" {
		return
	}
	box, err := inbox.Open(dir, inbox.Options{})
	if err != nil {
		b.log.Printf("inbox durable no disponible (%v): sigo sin él, riesgo de pérdida al reiniciar", err)
		return
	}
	b.box = box
	// WAL de efectos junto al inbox (Frente B): cierra la ventana
	// residual «enviado pero no marcado» — ese trozo queda
	// incierto en cuarentena y el replay NO lo reenvía a ciegas.
	ef, err := efectos.Open(filepath.Join(dir, "efectos"), efectos.Options{})
	if err != nil {
		b.log.Printf("registro de efectos no disponible (%v): el outbox sigue al-menos-una-vez en la ventana de corte", err)
		return
	}
	b.efectos = ef
	if cuarentena, err := ef.Cuarentena(); err == nil && len(cuarentena) > 0 {
		b.log.Printf("efectos inciertos en cuarentena al arrancar: %d (chase efectos cuarentena)", len(cuarentena))
	}
}

// processUpdate encola durable, confirma offset y recién entonces
// procesa. Devuelve el offset a guardar (update_id+1) siempre que
// el encolado haya quedado en disco o el update ya existiera.
// dispatchLane encola fn en el carril del chat: mismo chat en
// orden estricto, chats distintos en paralelo con tope global de
// ejecución. El cupo de pendientes se adquiere ANTES de encolar
// (backpressure sobre el sondeo, no goroutines esperando) y el
// carril se poda al vaciarse. Devuelve false si el contexto del
// canal se canceló esperando cupo: el mensaje queda durable en
// el inbox (o sin offset confirmado) y se reprocesa, no se pierde.
func (b *Bot) dispatchLane(chatID int64, fn func()) bool {
	b.lanesMu.Lock()
	if b.lanes == nil {
		b.lanes = map[int64]*lane{}
	}
	if b.laneSem == nil {
		n := b.laneSemCap
		if n <= 0 {
			n = 8
		}
		b.laneSem = make(chan struct{}, n)
	}
	if b.lanePending == nil {
		n := b.laneCap
		if n <= 0 {
			n = 64
		}
		b.lanePending = make(chan struct{}, n)
	}
	sem, pending := b.laneSem, b.lanePending
	b.lanesMu.Unlock()

	ctx := b.ctx()
	select {
	case pending <- struct{}{}:
	case <-ctx.Done():
		return false
	}
	b.laneWG.Add(1)
	b.lanesMu.Lock()
	l := b.lanes[chatID]
	if l == nil {
		l = &lane{}
		b.lanes[chatID] = l
	}
	l.queue = append(l.queue, func() {
		defer b.laneWG.Done()
		defer func() { <-pending }()
		// Recover por mensaje: un panic atendiendo un chat no
		// tumba el canal ni deja el carril muerto.
		defer func() {
			if r := recover(); r != nil && b.log != nil {
				b.log.Printf("panic atendiendo chat=%d: %v", chatID, r)
			}
		}()
		sem <- struct{}{}
		defer func() { <-sem }()
		fn()
	})
	start := !l.running
	l.running = true
	b.lanesMu.Unlock()
	if start {
		go b.laneWorker(chatID, l)
	}
	return true
}

// laneWorker drena la cola del chat en orden y poda el carril
// del mapa al vaciarse. Una goroutine por chat activo, nunca
// por mensaje en espera.
func (b *Bot) laneWorker(chatID int64, l *lane) {
	for {
		b.lanesMu.Lock()
		if len(l.queue) == 0 {
			l.running = false
			if b.lanes[chatID] == l {
				delete(b.lanes, chatID)
			}
			b.lanesMu.Unlock()
			return
		}
		job := l.queue[0]
		l.queue[0] = nil
		l.queue = l.queue[1:]
		b.lanesMu.Unlock()
		job()
	}
}

// waitLanes espera los carriles en curso (pruebas y apagado).
func (b *Bot) waitLanes() { b.laneWG.Wait() }

// processUpdate devuelve true si el update quedó aceptado
// (durable o encolado); false = no avanzar el offset.
func (b *Bot) processUpdate(u update) bool {
	chatID := int64(0)
	if u.Message != nil {
		chatID = u.Message.Chat.ID
	}
	if b.box == nil {
		return b.dispatchLane(chatID, func() {
			b.handle(u)
			b.saveOffset(u.UpdateID + 1)
		})
	}
	raw, _ := json.Marshal(u)
	msg, created, err := b.box.Enqueue("telegram", strconv.FormatInt(u.UpdateID, 10), strconv.FormatInt(chatID, 10), string(raw))
	if err != nil {
		// Sin encolado durable no se confirma offset: Telegram
		// re-entregará el update en el siguiente poll.
		b.log.Printf("inbox enqueue update=%d: %v (offset sin confirmar)", u.UpdateID, err)
		return false
	}
	b.saveOffset(u.UpdateID + 1)
	if !created && (msg.Status == inbox.Done || msg.Status == inbox.DeadLetter) {
		return true // re-entrega de algo ya cerrado: dedup
	}
	// Si el apagado corta la espera de cupo, el mensaje ya está
	// durable en el inbox y replayPending lo retoma al volver.
	return b.dispatchLane(chatID, func() {
		b.handle(u)
		if err := b.box.Complete(msg.ID); err != nil {
			b.log.Printf("inbox complete update=%d: %v", u.UpdateID, err)
		}
	})
}

// replayPending reanuda tras reinicio: primero trozos del outbox
// sin entregar, luego updates pendientes del inbox en orden.
func (b *Bot) replayPending() {
	if b.box == nil {
		return
	}
	if pending, err := b.box.PendingOutbound(); err == nil {
		for _, o := range pending {
			chatID, err := strconv.ParseInt(o.ChatID, 10, 64)
			if err != nil {
				continue
			}
			if b.deliverChunkID(chatID, o.Text, o.ID) {
				_ = b.box.MarkDelivered(o.ID)
			}
		}
	}
	for {
		msg, ok, err := b.box.ClaimNext("")
		if err != nil || !ok {
			return
		}
		var u update
		if err := json.Unmarshal([]byte(msg.Text), &u); err != nil {
			_ = b.box.DeadLetter(msg.ID, "update ilegible en inbox")
			continue
		}
		b.log.Printf("inbox: reprocesando update=%d tras reinicio", u.UpdateID)
		func() {
			defer func() {
				if r := recover(); r != nil {
					b.log.Printf("panic reprocesando update=%d: %v", u.UpdateID, r)
				}
			}()
			b.handle(u)
		}()
		if err := b.box.Complete(msg.ID); err != nil {
			b.log.Printf("inbox complete replay update=%d: %v", u.UpdateID, err)
			return
		}
	}
}

// deliverChunk envía un trozo sin identidad de outbox (envío
// directo sin WAL de inbox): paso nuevo cada vez.
func (b *Bot) deliverChunk(chatID int64, chunk string) bool {
	return b.deliverChunkID(chatID, chunk, efectos.NuevoID("telegram-directo"))
}

// deliverChunkID envía un trozo por el registro de efectos con
// la identidad estable del trozo del outbox. Reintento acotado
// solo ante rechazo definitivo (el mensaje no salió); un error
// ambiguo deja el trozo en cuarentena y NO se reintenta, ni en
// esta llamada ni en el replay tras reinicio. Telegram no ofrece
// clave nativa ni sonda de enviados: lo incierto lo resuelve el
// dueño con «chase efectos cuarentena».
func (b *Bot) deliverChunkID(chatID int64, chunk, pasoID string) bool {
	if b.efectos == nil {
		// Sin WAL (sin directorio durable): comportamiento
		// anterior declarado, reintento acotado al-menos-una-vez.
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				time.Sleep(time.Duration(attempt) * time.Second)
			}
			if _, err = b.api("sendMessage", map[string]any{"chat_id": chatID, "text": chunk}); err == nil {
				return true
			}
		}
		b.log.Printf("sendMessage chat=%d (3 intentos): %v", chatID, err)
		return false
	}
	ficha := efectos.Ficha{
		ID:          "telegram-" + efectos.HashArgs(pasoID)[:16],
		Herramienta: "telegram.sendMessage",
		Destino:     strconv.FormatInt(chatID, 10),
		Resumen:     "trozo de respuesta por Telegram",
		ArgsHash:    efectos.HashArgs(strconv.FormatInt(chatID, 10), chunk),
	}
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-b.ctx().Done():
				return false
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}
		_, err := b.efectos.Execute(context.Background(), ficha,
			func(_ context.Context, _ string) (string, error) {
				raw, err := b.api("sendMessage", map[string]any{"chat_id": chatID, "text": chunk})
				if err != nil {
					if esDefinitivo(err) {
						return "", efectos.Definitivo(err)
					}
					return "", err
				}
				return string(raw), nil
			}, nil)
		if err == nil {
			return true
		}
		if errors.Is(err, efectos.ErrCuarentena) {
			b.log.Printf("sendMessage chat=%d incierto, en cuarentena sin reintento ciego: %v", chatID, err)
			return false
		}
		// Rechazo definitivo (absent): reintento acotado seguro,
		// el mensaje consta que no salió.
		b.log.Printf("sendMessage chat=%d intento %d rechazado: %v", chatID, attempt+1, err)
	}
	return false
}

// sendOutbox encola cada trozo antes de enviarlo y marca entregado
// tras la aceptación: un reinicio reanuda en el trozo exacto.
func (b *Bot) sendOutbox(chatID int64, text string) {
	turn := fmt.Sprintf("tg-%d-%d-%d", chatID, time.Now().UnixNano(), turnSeq.Add(1))
	for i, chunk := range chunkText(text, 4000) {
		out, _, err := b.box.EnqueueOutbound(turn, i, "telegram", strconv.FormatInt(chatID, 10), chunk)
		if err != nil {
			b.log.Printf("outbox enqueue chat=%d: %v (envío directo)", chatID, err)
			b.deliverChunk(chatID, chunk)
			continue
		}
		if out.Delivered {
			continue
		}
		if !b.deliverChunkID(chatID, chunk, out.ID) {
			return // pendiente o en cuarentena: el replay respeta el WAL
		}
		_ = b.box.MarkDelivered(out.ID)
	}
}
