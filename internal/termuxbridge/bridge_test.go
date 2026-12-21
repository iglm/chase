package termuxbridge

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fake struct{ delay time.Duration }

func (f fake) LookPath(s string) (string, error) {
	if s == "emit" {
		return "/bin/emit", nil
	}
	return "", errors.New("no")
}
func (f fake) CombinedOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return []byte("ok " + filepath.Base(name)), nil
}

func TestInstalarListarCorrer(t *testing.T) {
	home := t.TempDir()
	b := New(Config{Home: home, Runner: fake{}})
	p, err := b.Instalar(ChannelWidget, "estado-chase.sh", "echo hola\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(p, ".shortcuts/estado-chase.sh") {
		t.Fatal(p)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o700 {
		t.Fatal(fi.Mode())
	}
	l, _ := b.Listar(ChannelWidget)
	if len(l) != 1 {
		t.Fatal(l)
	}
	res, err := b.Correr(context.Background(), ChannelWidget, "estado-chase.sh", nil, false, false)
	if err != nil || !strings.HasPrefix(res.Output, "ok") {
		t.Fatal(res, err)
	}
}

func TestRechazos(t *testing.T) {
	b := New(Config{Home: t.TempDir(), Runner: fake{}})
	if _, err := b.Instalar(ChannelWidget, "../x.sh", "echo"); !errors.Is(err, ErrInvalidTarget) {
		t.Fatal(err)
	}
	if _, err := b.Instalar(ChannelBoot, "x.sh", "api_key=secreto"); !errors.Is(err, ErrInvalidTarget) {
		t.Fatal(err)
	}
	if _, err := b.Correr(context.Background(), ChannelTasker, "no.sh", nil, true, false); !errors.Is(err, ErrConfirm) {
		t.Fatal(err)
	}
	if _, err := b.Correr(context.Background(), ChannelTasker, "no.sh", nil, false, false); !errors.Is(err, ErrAddonMissing) {
		t.Fatal(err)
	}
	if _, err := b.EmitirTasker(context.Background(), "wifi", nil, true); !errors.Is(err, ErrAddonMissing) {
		t.Fatal(err)
	}
}

func TestTimeout(t *testing.T) {
	home := t.TempDir()
	b := New(Config{Home: home, Runner: fake{delay: time.Second}, Timeout: 30 * time.Millisecond})
	if _, err := b.Instalar(ChannelTasker, "lento.sh", "sleep 9"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Correr(context.Background(), ChannelTasker, "lento.sh", nil, false, false); !errors.Is(err, ErrTimeout) {
		t.Fatal(err)
	}
}
