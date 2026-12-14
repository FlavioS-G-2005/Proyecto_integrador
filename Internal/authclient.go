// Paquete authclient: cliente HTTP del servicio de autenticación FastAPI.
package authclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var (
	ErrCredenciales         = errors.New("credenciales inválidas")
	ErrNoAutenticado        = errors.New("token ausente, inválido o expirado")
	ErrBloqueado            = errors.New("cuenta bloqueada temporalmente por intentos fallidos")
	ErrExiste               = errors.New("el usuario ya existe")
	ErrDatosInvalidos       = errors.New("datos de usuario inválidos (usuario de 3 a 32 caracteres y clave de 8 a 72)")
	ErrServicioNoDisponible = errors.New("el servicio de autenticación no está disponible")
)

type Sesion struct {
	Usuario string `json:"usuario"`
	Rol     string `json:"rol"`
}

type Cliente struct {
	base string
	http *http.Client
}

func Nuevo(baseURL string, timeout time.Duration) *Cliente {
	return &Cliente{base: baseURL, http: &http.Client{Timeout: timeout}}
}

// hacer envía la petición y devuelve el código HTTP. Un fallo de red o un 5xx
// se informan como ErrServicioNoDisponible.
func (c *Cliente) hacer(metodo, ruta, token string, cuerpo, destino any) (int, error) {
	var lector *bytes.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			return 0, err
		}
		lector = bytes.NewReader(datos)
	} else {
		lector = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(metodo, c.base+ruta, lector)
	if err != nil {
		return 0, err
	}
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrServicioNoDisponible, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		return resp.StatusCode, ErrServicioNoDisponible
	}
	if destino != nil && resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(destino); err != nil {
			return resp.StatusCode, fmt.Errorf("respuesta inesperada del servicio de autenticación: %w", err)
		}
	}
	return resp.StatusCode, nil
}

func (c *Cliente) Registrar(usuario, clave string) error {
	estado, err := c.hacer(http.MethodPost, "/register", "", map[string]string{"usuario": usuario, "clave": clave}, nil)
	if err != nil {
		return err
	}
	switch estado {
	case http.StatusCreated:
		return nil
	case http.StatusConflict:
		return ErrExiste
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return ErrDatosInvalidos
	}
	return fmt.Errorf("respuesta inesperada del servicio de autenticación: %d", estado)
}

func (c *Cliente) Login(usuario, clave string) (string, error) {
	var salida struct {
		Token string `json:"token"`
	}
	estado, err := c.hacer(http.MethodPost, "/login", "", map[string]string{"usuario": usuario, "clave": clave}, &salida)
	if err != nil {
		return "", err
	}
	switch estado {
	case http.StatusOK:
		return salida.Token, nil
	case http.StatusUnauthorized:
		return "", ErrCredenciales
	case http.StatusTooManyRequests:
		return "", ErrBloqueado
	case http.StatusUnprocessableEntity, http.StatusBadRequest:
		return "", ErrCredenciales
	}
	return "", fmt.Errorf("respuesta inesperada del servicio de autenticación: %d", estado)
}

func (c *Cliente) Verificar(token string) (Sesion, error) {
	var s Sesion
	estado, err := c.hacer(http.MethodGet, "/verify", token, nil, &s)
	if err != nil {
		return Sesion{}, err
	}
	if estado == http.StatusOK {
		return s, nil
	}
	if estado == http.StatusUnauthorized {
		return Sesion{}, ErrNoAutenticado
	}
	return Sesion{}, fmt.Errorf("respuesta inesperada del servicio de autenticación: %d", estado)
}
