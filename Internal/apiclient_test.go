package apiclient

import (
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"app-go/internal/api"
	"app-go/internal/authclient"
	"app-go/internal/store"
)

type authDoble struct{}

func (authDoble) Registrar(u, c string) error { return nil }
func (authDoble) Login(u, c string) (string, error) {
	if c != "clave-correcta" {
		return "", authclient.ErrCredenciales
	}
	return "tok-" + u, nil
}
func (authDoble) Verificar(t string) (authclient.Sesion, error) {
	if t == "tok-admin" {
		return authclient.Sesion{Usuario: "admin", Rol: api.RolAdmin}, nil
	}
	return authclient.Sesion{}, authclient.ErrNoAutenticado
}

func TestFlujoCompletoClienteServidor(t *testing.T) {
	srv := httptest.NewServer((&api.API{Repo: store.NuevaMemoria(), Auth: authDoble{}}).Rutas())
	defer srv.Close()
	c, err := Nuevo(srv.URL, "", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Listar(); err == nil {
		t.Fatal("listar sin sesión debe fallar")
	} else if e := new(ErrAPI); !errors.As(err, &e) || e.Estado != 401 {
		t.Fatalf("se esperaba 401, se obtuvo %v", err)
	}
	if err := c.Login("admin", "mala"); err == nil {
		t.Fatal("login inválido debe fallar")
	}
	if err := c.Login("admin", "clave-correcta"); err != nil {
		t.Fatal(err)
	}
	img, err := c.Crear("foto.jpg", "jpg", 2.5)
	if err != nil || img.ObtenerID() == "" {
		t.Fatalf("crear: %v %v", img, err)
	}
	if lista, err := c.Listar(); err != nil || len(lista) != 1 {
		t.Fatalf("listar: %v %v", lista, err)
	}
	if r, err := c.Renombrar(img.ObtenerID(), "nueva.jpg"); err != nil || r.Nombre != "nueva.jpg" {
		t.Fatalf("renombrar: %v %v", r, err)
	}
	if err := c.Eliminar(img.ObtenerID()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Obtener(img.ObtenerID()); err == nil {
		t.Fatal("la imagen eliminada no debe existir")
	}
}

func TestErrorDeConexion(t *testing.T) {
	c, _ := Nuevo("http://127.0.0.1:1", "", time.Second) // puerto sin servidor
	if _, err := c.Listar(); !errors.Is(err, ErrConexion) {
		t.Fatalf("se esperaba ErrConexion, se obtuvo %v", err)
	}
}

func TestDireccionInvalida(t *testing.T) {
	if _, err := Nuevo("no es una url", "", time.Second); err == nil {
		t.Fatal("una dirección inválida debe rechazarse")
	}
}
