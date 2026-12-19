package telegram

import (
	"sync"
	"testing"
	"time"
)

// Carriles por chat: un chat lento no frena a otro, y el mismo
// chat conserva el orden de llegada.
func TestCarrilesPorChatParaleloYOrden(t *testing.T) {
	b := &Bot{}
	started := make(chan struct{})
	release := make(chan struct{})
	var mu sync.Mutex
	var order []string
	b.dispatchLane(1, func() {
		close(started)
		<-release
		mu.Lock()
		order = append(order, "uno-lento")
		mu.Unlock()
	})
	<-started
	done2 := make(chan struct{})
	b.dispatchLane(2, func() { close(done2) })
	select {
	case <-done2:
	case <-time.After(2 * time.Second):
		t.Fatal("el chat 2 quedó frenado por el chat 1")
	}
	b.dispatchLane(1, func() {
		mu.Lock()
		order = append(order, "uno-segundo")
		mu.Unlock()
	})
	close(release)
	b.waitLanes()
	mu.Lock()
	defer mu.Unlock()
	if len(order) != 2 || order[0] != "uno-lento" || order[1] != "uno-segundo" {
		t.Fatalf("orden del mismo chat = %v", order)
	}
}
