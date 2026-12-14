package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNuevaImagen(t *testing.T) {
	img, err := NuevaImagen("entrega_sur.jpg", "jpg", 2.5)
	if err != nil {
		t.Fatalf("no se esperaba error y se obtuvo: %v", err)
	}
	if len(img.ObtenerID()) != 16 {
		t.Fatalf("el ID debe tener 16 caracteres hex, se obtuvo %q", img.ObtenerID())
	}
	if img.Meta.PesoMB != 2.5 {
		t.Fatalf("peso esperado 2.5, obtenido %v", img.Meta.PesoMB)
	}
}

func TestIDsUnicos(t *testing.T) {
	a, _ := NuevaImagen("a.jpg", "jpg", 1)
	b, _ := NuevaImagen("b.jpg", "jpg", 1)
	if a.ObtenerID() == b.ObtenerID() {
		t.Fatal("dos imágenes creadas seguidas no pueden compartir ID")
	}
}

func TestValidacionesError(t *testing.T) {
	casos := []struct {
		nombre, formato string
		peso            float64
		motivo          string
	}{
		{"", "jpg", 1.0, "nombre vacío"},
		{"foto.jpg", "jpg", -3, "peso negativo"},
		{"foto.jpg", "jpg", 0, "peso cero"},
		{"foto.jpg", "jpg", 500, "peso excesivo"},
		{"documento.pdf", "pdf", 1.2, "formato no permitido"},
		{"foto.png", "jpg", 1.0, "nombre no coincide con el formato"},
		{"../secreto.jpg", "jpg", 1.0, "separadores de ruta"},
		{strings.Repeat("a", 120) + ".jpg", "jpg", 1.0, "nombre demasiado largo"},
	}
	for _, c := range casos {
		if _, err := NuevaImagen(c.nombre, c.formato, c.peso); err == nil {
			t.Errorf("se esperaba error por: %s", c.motivo)
		}
	}
}

func TestCambiarNombre(t *testing.T) {
	img, _ := NuevaImagen("original.png", "png", 1.5)
	if err := img.CambiarNombre("actualizada.png"); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if img.Nombre != "actualizada.png" {
		t.Fatalf("se esperaba 'actualizada.png', se obtuvo '%s'", img.Nombre)
	}
	if err := img.CambiarNombre("otra.jpg"); err == nil {
		t.Fatal("no debe permitir cambiar la extensión a otro formato")
	}
	if img.Nombre != "actualizada.png" {
		t.Fatal("un cambio inválido no debe alterar el estado")
	}
}

func TestJSONConservaID(t *testing.T) {
	img, _ := NuevaImagen("foto.jpg", "jpg", 2)
	datos, err := json.Marshal(img)
	if err != nil {
		t.Fatal(err)
	}
	var copia Imagen
	if err := json.Unmarshal(datos, &copia); err != nil {
		t.Fatal(err)
	}
	if copia.ObtenerID() != img.ObtenerID() || copia.Nombre != "foto.jpg" {
		t.Fatalf("la deserialización perdió datos: %+v", copia)
	}
}
