package graphql

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConsultaYErrores(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p peticion
		json.NewDecoder(r.Body).Decode(&p)
		if r.Header.Get("Authorization") != "Bearer t" {
			t.Errorf("sin token")
		}
		if p.Variables["id"] == "malo" {
			w.Write([]byte(`{"data":null,"errors":[{"message":"no existe","path":["libro"]}]}`))
			return
		}
		w.Write([]byte(`{"data":{"libro":{"titulo":"Café"}}}`))
	}))
	defer srv.Close()
	c := &Cliente{URL: srv.URL, Token: "t"}
	var salida struct {
		Libro struct {
			Titulo string `json:"titulo"`
		} `json:"libro"`
	}
	err := c.Ejecutar(context.Background(), "query($id:ID!){libro(id:$id){titulo}}", map[string]any{"id": "1"}, &salida)
	if err != nil || salida.Libro.Titulo != "Café" {
		t.Fatalf("%+v %v", salida, err)
	}
	err = c.Ejecutar(context.Background(), "query{libro{titulo}}", map[string]any{"id": "malo"}, &salida)
	var errs Errores
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Mensaje != "no existe" {
		t.Fatalf("errores %v", err)
	}
}
