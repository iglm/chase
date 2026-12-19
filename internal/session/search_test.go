package session

import "testing"

func TestSearchSesiones(t *testing.T) {
	s := New(t.TempDir() + "/s.json")
	s.Record("chat1", "hablamos del riego del Cesar", "quedaron 16 posiciones", "modelo")
	s.Record("chat2", "otra cosa", "sin relacion", "modelo")
	h := s.Search("riego Cesar", 8)
	if len(h) != 1 || h[0].SessionID != "chat1" {
		t.Fatalf("%+v", h)
	}
}
