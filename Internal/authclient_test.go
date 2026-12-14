package authclient

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func fastapiFalso() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"token":"abc","rol":"admin","expira_en":900}`))
	})
	mux.HandleFunc("POST /register", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusConflict) })
	mux.HandleFunc("GET /verify", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer abc" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"usuario":"admin","rol":"admin"}`))
	})
	return httptest.NewServer(mux)
}

func TestClienteContraFastAPI(t *testing.T) {
	srv := fastapiFalso()
	defer srv.Close()
	c := Nuevo(srv.URL, time.Second)
	if tok, err := c.Login("admin", "x"); err != nil || tok != "abc" {
		t.Fatalf("login: %q %v", tok, err)
	}
	if s, err := c.Verificar("abc"); err != nil || s.Rol != "admin" {
		t.Fatalf("verificar: %v %v", s, err)
	}
	if _, err := c.Verificar("otro"); !errors.Is(err, ErrNoAutenticado) {
		t.Fatalf("se esperaba ErrNoAutenticado, se obtuvo %v", err)
	}
	if err := c.Registrar("ana", "ClaveSegura-1"); !errors.Is(err, ErrExiste) {
		t.Fatalf("se esperaba ErrExiste, se obtuvo %v", err)
	}
}

func TestServicioCaido(t *testing.T) {
	c := Nuevo("http://127.0.0.1:1", time.Second)
	if _, err := c.Login("a", "b"); !errors.Is(err, ErrServicioNoDisponible) {
		t.Fatalf("se esperaba ErrServicioNoDisponible, se obtuvo %v", err)
	}
	if _, err := c.Verificar("t"); !errors.Is(err, ErrServicioNoDisponible) {
		t.Fatalf("se esperaba ErrServicioNoDisponible, se obtuvo %v", err)
	}
}
