// Paquete models: entidades del dominio (imágenes corporativas) y sus reglas de negocio.
package models

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"strings"
)

const (
	pesoMaximoMB   = 50
	largoMaxNombre = 100
)

// COMPOSICIÓN: Metadata agrupa datos técnicos y se incluye dentro de Imagen.
type Metadata struct {
	Resolucion string  `json:"resolucion"`
	PesoMB     float64 `json:"peso_mb"`
}

// Imagen es la entidad principal.
// ENCAPSULAMIENTO: el campo id no está exportado; solo se lee con ObtenerID.
type Imagen struct {
	id      string
	Nombre  string
	Formato string
	Meta    Metadata
}

// imagenJSON es la representación serializada (incluye el id, que es privado en Imagen).
type imagenJSON struct {
	ID      string   `json:"id"`
	Nombre  string   `json:"nombre"`
	Formato string   `json:"formato"`
	Meta    Metadata `json:"meta"`
}

// validarNombre aplica las reglas de nombre de archivo según el formato.
func validarNombre(nombre, formato string) error {
	if nombre == "" {
		return errors.New("error: el nombre de la imagen no puede estar vacío")
	}
	if len(nombre) > largoMaxNombre {
		return errors.New("error: el nombre es demasiado largo (máximo 100 caracteres)")
	}
	if strings.ContainsAny(nombre, `/\`) || strings.Contains(nombre, "..") {
		return errors.New("error: el nombre no puede contener separadores de ruta")
	}
	if !strings.HasSuffix(strings.ToLower(nombre), "."+formato) {
		return errors.New("error: solo se permiten formatos .jpg o .png y el nombre debe coincidir con el formato")
	}
	return nil
}

// NuevaImagen es la FUNCIÓN CONSTRUCTORA: solo crea objetos con estado válido.
func NuevaImagen(nombre, formato string, peso float64) (*Imagen, error) {
	nombre = strings.TrimSpace(nombre)
	formato = strings.ToLower(strings.TrimSpace(formato))

	if nombre == "" {
		return nil, errors.New("error: el nombre de la imagen no puede estar vacío")
	}
	if math.IsNaN(peso) || math.IsInf(peso, 0) || peso <= 0 {
		return nil, errors.New("error: el peso debe ser mayor a cero")
	}
	if peso > pesoMaximoMB {
		return nil, errors.New("error: el peso máximo permitido es 50 MB")
	}
	if formato != "jpg" && formato != "png" {
		return nil, errors.New("error: solo se permiten formatos .jpg o .png")
	}
	if err := validarNombre(nombre, formato); err != nil {
		return nil, err
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return nil, errors.New("error: no se pudo generar el identificador")
	}
	return &Imagen{
		id:      hex.EncodeToString(b),
		Nombre:  nombre,
		Formato: formato,
		Meta:    Metadata{Resolucion: "1920x1080", PesoMB: peso}, // dato simulado
	}, nil
}

// ObtenerID: getter del campo privado.
func (i *Imagen) ObtenerID() string { return i.id }

// CambiarNombre: RECEPTOR POR PUNTERO, modifica el estado y valida antes de aplicar.
func (i *Imagen) CambiarNombre(nuevoNombre string) error {
	nuevoNombre = strings.TrimSpace(nuevoNombre)
	if err := validarNombre(nuevoNombre, i.Formato); err != nil {
		return err
	}
	i.Nombre = nuevoNombre
	return nil
}

// MarshalJSON permite serializar el id privado (receptor por valor: funciona con Imagen y *Imagen).
func (i Imagen) MarshalJSON() ([]byte, error) {
	return json.Marshal(imagenJSON{ID: i.id, Nombre: i.Nombre, Formato: i.Formato, Meta: i.Meta})
}

// UnmarshalJSON reconstruye la imagen, incluido el id, al leer datos del disco o de la red.
func (i *Imagen) UnmarshalJSON(datos []byte) error {
	var v imagenJSON
	if err := json.Unmarshal(datos, &v); err != nil {
		return err
	}
	i.id, i.Nombre, i.Formato, i.Meta = v.ID, v.Nombre, v.Formato, v.Meta
	return nil
}
