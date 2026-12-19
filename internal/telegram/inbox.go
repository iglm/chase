package telegram

// Integración Fase 2: Telegram sobre el inbox/outbox durable.
//
// Contrato: cada update se encola en el WAL (fsync) ANTES de
// guardar el offset y antes de procesarlo; la deduplicación por
// canal+update_id hace que una re-entrega de Telegram no se
// procese dos veces. Al reiniciar, los pendientes del inbox se
// reprocesan y los trozos del outbox no entregados se reenvían.
// Ventana residual declarada: un corte entre el envío aceptado por
// Telegram y MarkDelivered puede repetir ese trozo (al-menos-una-
// vez en ese punto), nunca perderlo.

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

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
}

// processUpdate encola durable, confirma offset y recién entonces
// procesa. Devuelve el offset a guardar (update_id+1) siempre que
// el encolado haya quedado en disco o el update ya existiera.
// dispatchLane corre fn en el carril del chat: mismo chat en
// orden, chats distintos en paralelo con tope global de 8.
func (b *Bot) dispatchLane(chatID int64, fn func()) {
	b.lanesMu.Lock()
	if b.lanes == nil {
		b.lanes = map[int64]*sync.Mutex{}
	}
	if b.laneSem == nil {
		b.laneSem = make(chan struct{}, 8)
	}
	lane := b.lanes[chatID]
	if lane == nil {
		lane = &sync.Mutex{}
		b.lanes[chatID] = lane
	}
	b.lanesMu.Unlock()
	b.laneWG.Add(1)
	go func() {
		defer b.laneWG.Done()
		b.laneSem <- struct{}{}
		defer func() { <-b.laneSem }()
		lane.Lock()
		defer lane.Unlock()
		fn()
	}()
}

// waitLanes espera los carriles en curso (pruebas y apagado).
func (b *Bot) waitLanes() { b.laneWG.Wait() }

func (b *Bot) processUpdate(u update) {
	chatID := int64(0)
	if u.Message != nil {
		chatID = u.Message.Chat.ID
	}
	if b.box == nil {
		b.dispatchLane(chatID, func() {
			b.handle(u)
			b.saveOffset(u.UpdateID + 1)
		})
		return
	}
	raw, _ := json.Marshal(u)
	msg, created, err := b.box.Enqueue("telegram", strconv.FormatInt(u.UpdateID, 10), strconv.FormatInt(chatID, 10), string(raw))
	if err != nil {
		// Sin encolado durable no se confirma offset: Telegram
		// re-entregará el update en el siguiente poll.
		b.log.Printf("inbox enqueue update=%d: %v (offset sin confirmar)", u.UpdateID, err)
		return
	}
	b.saveOffset(u.UpdateID + 1)
	if !created && (msg.Status == inbox.Done || msg.Status == inbox.DeadLetter) {
		return // re-entrega de algo ya cerrado: dedup
	}
	b.dispatchLane(chatID, func() {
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
			if b.deliverChunk(chatID, o.Text) {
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
		b.handle(u)
		if err := b.box.Complete(msg.ID); err != nil {
			b.log.Printf("inbox complete replay update=%d: %v", u.UpdateID, err)
			return
		}
	}
}

// deliverChunk envía un trozo con reintento acotado (3 intentos).
func (b *Bot) deliverChunk(chatID int64, chunk string) bool {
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
		if !b.deliverChunk(chatID, chunk) {
			return // queda pendiente: replayPending lo reenvía
		}
		_ = b.box.MarkDelivered(out.ID)
	}
}
