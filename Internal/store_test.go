package store

import (
	"errors"
	"path/filepath"
	"testing"

	"app-go/internal/models"
)

func nueva(t *testing.T, n string) *models.Imagen {
	t.Helper()
	img, err := models.NuevaImagen(n, "jpg", 1)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestMemoriaCRUD(t *testing.T) {
	var r Repositorio = NuevaMemoria()
	a := nueva(t, "a.jpg")
	if err := r.Crear(a); err != nil {
		t.Fatal(err)
	}
	if err := r.Crear(a); !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado, se obtuvo %v", err)
	}
	got, err := r.Obtener(a.ObtenerID())
	if err != nil || got.Nombre != "a.jpg" {
		t.Fatalf("obtener falló: %v %v", got, err)
	}
	got.CambiarNombre("b.jpg")
	if orig, _ := r.Obtener(a.ObtenerID()); orig.Nombre != "a.jpg" {
		t.Fatal("modificar la copia no debe alterar el repositorio")
	}
	if err := r.Actualizar(got); err != nil {
		t.Fatal(err)
	}
	if orig, _ := r.Obtener(a.ObtenerID()); orig.Nombre != "b.jpg" {
		t.Fatal("Actualizar no aplicó el cambio")
	}
	if err := r.Eliminar(a.ObtenerID()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Obtener(a.ObtenerID()); !errors.Is(err, ErrNoEncontrado) {
		t.Fatal("la imagen eliminada no debe existir")
	}
	if err := r.Eliminar("no-existe"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatal("eliminar inexistente debe devolver ErrNoEncontrado")
	}
}

func TestArchivoPersiste(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "datos.json")
	r1, err := NuevoArchivo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	a := nueva(t, "persistente.jpg")
	if err := r1.Crear(a); err != nil {
		t.Fatal(err)
	}
	r2, err := NuevoArchivo(ruta) // simula reinicio del servidor
	if err != nil {
		t.Fatal(err)
	}
	got, err := r2.Obtener(a.ObtenerID())
	if err != nil || got.Nombre != "persistente.jpg" {
		t.Fatalf("los datos no sobrevivieron al reinicio: %v %v", got, err)
	}
}
