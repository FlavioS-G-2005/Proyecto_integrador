// Paquete store: persistencia de imágenes detrás de una INTERFAZ.
// La interfaz se justifica porque hay dos implementaciones reales (memoria y archivo)
// y porque permite probar el servidor sin depender del almacenamiento.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"app-go/internal/models"
)

var (
	ErrNoEncontrado = errors.New("imagen no encontrada")
	ErrDuplicado    = errors.New("ya existe una imagen con ese identificador")
)

type Repositorio interface {
	Crear(img *models.Imagen) error
	Listar() []*models.Imagen
	Obtener(id string) (*models.Imagen, error)
	Actualizar(img *models.Imagen) error
	Eliminar(id string) error
}

// Memoria guarda las imágenes en RAM (seguro para uso concurrente).
type Memoria struct {
	mu    sync.RWMutex
	orden []string
	datos map[string]models.Imagen
}

func NuevaMemoria() *Memoria {
	return &Memoria{datos: map[string]models.Imagen{}}
}

func (m *Memoria) Crear(img *models.Imagen) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := img.ObtenerID()
	if _, ok := m.datos[id]; ok {
		return ErrDuplicado
	}
	m.datos[id] = *img
	m.orden = append(m.orden, id)
	return nil
}

func (m *Memoria) Listar() []*models.Imagen {
	m.mu.RLock()
	defer m.mu.RUnlock()
	salida := make([]*models.Imagen, 0, len(m.orden))
	for _, id := range m.orden {
		c := m.datos[id]
		salida = append(salida, &c)
	}
	return salida
}

func (m *Memoria) Obtener(id string) (*models.Imagen, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.datos[id]
	if !ok {
		return nil, ErrNoEncontrado
	}
	return &v, nil // copia: el llamador no modifica el estado interno
}

func (m *Memoria) Actualizar(img *models.Imagen) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.datos[img.ObtenerID()]; !ok {
		return ErrNoEncontrado
	}
	m.datos[img.ObtenerID()] = *img
	return nil
}

func (m *Memoria) Eliminar(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.datos[id]; !ok {
		return ErrNoEncontrado
	}
	delete(m.datos, id)
	for i, v := range m.orden {
		if v == id {
			m.orden = append(m.orden[:i], m.orden[i+1:]...)
			break
		}
	}
	return nil
}

// Archivo es COMPOSICIÓN sobre Memoria: delega las operaciones y además persiste a un JSON.
type Archivo struct {
	mem  *Memoria
	ruta string
	mu   sync.Mutex
}

func NuevoArchivo(ruta string) (*Archivo, error) {
	a := &Archivo{mem: NuevaMemoria(), ruta: ruta}
	datos, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	var imgs []*models.Imagen
	if err := json.Unmarshal(datos, &imgs); err != nil {
		return nil, errors.New("el archivo de datos está dañado: " + err.Error())
	}
	for _, img := range imgs {
		if err := a.mem.Crear(img); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func (a *Archivo) guardar() error {
	datos, err := json.MarshalIndent(a.mem.Listar(), "", "  ")
	if err != nil {
		return err
	}
	tmp := a.ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, a.ruta) // escritura atómica
}

func (a *Archivo) mutar(op func() error) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := op(); err != nil {
		return err
	}
	return a.guardar()
}

func (a *Archivo) Crear(img *models.Imagen) error {
	return a.mutar(func() error { return a.mem.Crear(img) })
}
func (a *Archivo) Actualizar(img *models.Imagen) error {
	return a.mutar(func() error { return a.mem.Actualizar(img) })
}
func (a *Archivo) Eliminar(id string) error {
	return a.mutar(func() error { return a.mem.Eliminar(id) })
}
func (a *Archivo) Listar() []*models.Imagen                  { return a.mem.Listar() }
func (a *Archivo) Obtener(id string) (*models.Imagen, error) { return a.mem.Obtener(id) }
