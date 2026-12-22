package localmodel

// Lock de destino para descargas (goroutines P1, 2026-12-21):
// dos descargas del mismo modelo/motor —dos goroutines o dos
// procesos Chase— escribían el mismo .part a la vez y se
// corrompían entre sí. El lock es un archivo O_EXCL junto al
// destino con latido (mtime renovado): si el dueño muere, el
// lock vence y otro lo toma; si vive, los demás esperan con
// contexto cancelable en vez de pisar el parcial.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	destLockHeartbeat = 20 * time.Second
	destLockStale     = 90 * time.Second
)

type destLock struct {
	path  string
	token string
	stop  chan struct{}
	done  chan struct{}
}

func acquireDestLock(ctx context.Context, dst string) (*destLock, error) {
	lockPath := dst + ".lock"
	raw := make([]byte, 8)
	_, _ = rand.Read(raw)
	token := strconv.Itoa(os.Getpid()) + "-" + hex.EncodeToString(raw) + "\n"
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			if _, werr := f.WriteString(token); werr != nil {
				f.Close()
				_ = os.Remove(lockPath)
				return nil, werr
			}
			_ = f.Sync()
			f.Close()
			l := &destLock{path: lockPath, token: token, stop: make(chan struct{}), done: make(chan struct{})}
			go l.heartbeat()
			return l, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
		// Dueño muerto: sin latido reciente el lock se roba. Se
		// re-verifica el mtime justo antes de borrar para no
		// quitar un lock fresco que reemplazó al vencido.
		if info, serr := os.Stat(lockPath); serr == nil && time.Since(info.ModTime()) > destLockStale {
			if again, serr := os.Stat(lockPath); serr == nil &&
				again.ModTime().Equal(info.ModTime()) && again.Size() == info.Size() {
				_ = os.Remove(lockPath)
				continue
			}
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("esperando el lock de descarga de %s: %w", dst, ctx.Err())
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func (l *destLock) heartbeat() {
	defer close(l.done)
	t := time.NewTicker(destLockHeartbeat)
	defer t.Stop()
	for {
		select {
		case <-l.stop:
			return
		case now := <-t.C:
			_ = os.Chtimes(l.path, now, now)
		}
	}
}

// Release detiene el latido y borra el lock solo si sigue siendo
// nuestro (un lock robado tras un cuelgue largo ya es de otro).
func (l *destLock) Release() {
	if l == nil {
		return
	}
	close(l.stop)
	<-l.done
	if data, err := os.ReadFile(l.path); err == nil && strings.TrimSpace(string(data)) == strings.TrimSpace(l.token) {
		_ = os.Remove(l.path)
	}
}
