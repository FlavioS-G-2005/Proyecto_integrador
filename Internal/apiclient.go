// Paquete apiclient: cliente HTTP del servidor SIGRIC (lo usa el cliente de consola).
package apiclient

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"app-go/internal/models"
)

// ErrConexion indica que no se pudo llegar al servidor (red caída, servidor apagado, TLS, etc.).
var ErrConexion = errors.New("no se pudo conectar con el servidor")

// ErrAPI es una respuesta de error controlada del servidor (4xx o 5xx).
type ErrAPI struct {
	Estado  int
	Mensaje string
}

func (e *ErrAPI) Error() string { return fmt.Sprintf("%d: %s", e.Estado, e.Mensaje) }

type Cliente struct {
	base  string
	http  *http.Client
	Token string
}

// Nuevo crea el cliente. Si caPEM no está vacío, se confía además en ese certificado (HTTPS con certificado propio).
func Nuevo(baseURL, caPEM string, timeout time.Duration) (*Cliente, error) {
	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("dirección del servidor inválida %q: %w", baseURL, err)
	}
	tr := &http.Transport{}
	if caPEM != "" {
		datos, err := os.ReadFile(caPEM)
		if err != nil {
			return nil, fmt.Errorf("no se pudo leer el certificado %q: %w", caPEM, err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(datos) {
			return nil, errors.New("el archivo de certificado no es un PEM válido")
		}
		tr.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	}
	return &Cliente{base: baseURL, http: &http.Client{Timeout: timeout, Transport: tr}}, nil
}

func (c *Cliente) hacer(metodo, ruta string, cuerpo, destino any) error {
	var datos []byte
	if cuerpo != nil {
		var err error
		if datos, err = json.Marshal(cuerpo); err != nil { // SERIALIZACIÓN
			return err
		}
	}
	req, err := http.NewRequest(metodo, c.base+ruta, bytes.NewReader(datos))
	if err != nil {
		return err
	}
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w (%v)", ErrConexion, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var e struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&e)
		if e.Error == "" {
			e.Error = http.StatusText(resp.StatusCode)
		}
		return &ErrAPI{Estado: resp.StatusCode, Mensaje: e.Error}
	}
	if destino != nil {
		if err := json.NewDecoder(resp.Body).Decode(destino); err != nil { // DESERIALIZACIÓN
			return fmt.Errorf("respuesta inesperada del servidor: %w", err)
		}
	}
	return nil
}

func (c *Cliente) Registro(usuario, clave string) error {
	return c.hacer("POST", "/registro", map[string]string{"usuario": usuario, "clave": clave}, nil)
}

func (c *Cliente) Login(usuario, clave string) error {
	var s struct {
		Token string `json:"token"`
	}
	if err := c.hacer("POST", "/login", map[string]string{"usuario": usuario, "clave": clave}, &s); err != nil {
		return err
	}
	c.Token = s.Token
	return nil
}

func (c *Cliente) CerrarSesion() { c.Token = "" }

func (c *Cliente) Listar() ([]models.Imagen, error) {
	var l []models.Imagen
	err := c.hacer("GET", "/imagenes", nil, &l)
	return l, err
}

func (c *Cliente) Obtener(id string) (*models.Imagen, error) {
	var img models.Imagen
	if err := c.hacer("GET", "/imagenes/"+url.PathEscape(id), nil, &img); err != nil {
		return nil, err
	}
	return &img, nil
}

func (c *Cliente) Crear(nombre, formato string, pesoMB float64) (*models.Imagen, error) {
	var img models.Imagen
	cuerpo := map[string]any{"nombre": nombre, "formato": formato, "peso_mb": pesoMB}
	if err := c.hacer("POST", "/imagenes", cuerpo, &img); err != nil {
		return nil, err
	}
	return &img, nil
}

func (c *Cliente) Renombrar(id, nombre string) (*models.Imagen, error) {
	var img models.Imagen
	if err := c.hacer("PUT", "/imagenes/"+url.PathEscape(id), map[string]string{"nombre": nombre}, &img); err != nil {
		return nil, err
	}
	return &img, nil
}

func (c *Cliente) Eliminar(id string) error {
	return c.hacer("DELETE", "/imagenes/"+url.PathEscape(id), nil, nil)
}
