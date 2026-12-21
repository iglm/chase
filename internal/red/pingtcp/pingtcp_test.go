package pingtcp

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestSerieLocal(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	res, err := Serie(context.Background(), ln.Addr().String(), 5, 0, time.Second)
	if err != nil || res.Exitos != 5 || res.Perdidos != 0 || res.Promedio <= 0 {
		t.Fatalf("%+v %v", res, err)
	}
	// Puerto cerrado: se cuenta perdido, no se disfraza.
	ln2, _ := net.Listen("tcp", "127.0.0.1:0")
	dir := ln2.Addr().String()
	ln2.Close()
	res, err = Serie(context.Background(), dir, 2, 0, time.Second)
	if err != nil || res.Perdidos != 2 || len(res.Errores) != 2 {
		t.Fatalf("cerrado: %+v %v", res, err)
	}
}
