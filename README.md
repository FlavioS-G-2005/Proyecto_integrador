# SIGRIC: gestión segura de imágenes corporativas

Sistema cliente-servidor en **Go** con autenticación delegada a un servicio **FastAPI**.
Proyecto Integrador (Go, Ciberseguridad, Tecnología y Sociedad, Redes).

## Arquitectura

```text
 Cliente Go  ──HTTP/HTTPS──▶  Servidor Go  ──HTTP──▶  Servicio FastAPI
 (cmd/client)   JSON          (cmd/server)    JSON     (auth-service)
                                  │                      bcrypt, tokens,
                                  ▼                      bloqueo por intentos
                          Repositorio (interfaz)
                          memoria o archivo JSON
```

- **Cliente** (`cmd/client`): menú de consola. Dirección configurable con `-server` o `SIGRIC_SERVER`.
- **Servidor** (`cmd/server`): API REST. IP y puerto con `-addr` o `SIGRIC_ADDR`. HTTPS opcional con `-cert` y `-key`.
- **Servicio FastAPI** (`auth-service`): registro, login (bcrypt costo 12), tokens con expiración y verificación.

## Estructura

```text
app-go/
├── go.mod, README.md, LICENSE, CREDITOS.md, USO_DE_IA.md, config.ejemplo.env
├── cmd/{server,client,gencert}/main.go
├── internal/
│   ├── models/      # Imagen, Metadata, constructor, validaciones, método con puntero
│   ├── store/       # interfaz Repositorio + Memoria + Archivo (composición)
│   ├── authclient/  # cliente HTTP hacia FastAPI
│   ├── api/         # rutas, middleware de autenticación/roles, respuestas JSON
│   └── apiclient/   # cliente HTTP hacia el servidor (usado por cmd/client)
├── auth-service/    # FastAPI: main.py, test_auth.py, demo_hash.py, requirements.txt
└── pruebas.ps1, pruebas.sh
```

## Requisitos
Go 1.22 o superior, Python 3.10 o superior.

## Puesta en marcha (3 terminales)

Defina antes las claves de **demostración** (mínimo 8 caracteres, no use claves reales).
No se guardan en el repositorio.

PowerShell:
```powershell
$env:SIGRIC_CLAVE_ADMIN='defina-una-clave-1'
$env:SIGRIC_CLAVE_USUARIO='defina-otra-clave-2'
```
Bash: `export SIGRIC_CLAVE_ADMIN='...'` y `export SIGRIC_CLAVE_USUARIO='...'`.

**Terminal 1: servicio de autenticación**
```powershell
cd auth-service
pip install -r requirements.txt
python -m uvicorn main:app --port 8001
```

**Terminal 2: servidor Go** (desde la raíz del proyecto)
```powershell
go run ./cmd/server
```
Opciones: `-addr 0.0.0.0:8080`, `-auth-url http://127.0.0.1:8001`, `-datos datos.json` (persistir), `-cert` y `-key` (HTTPS).

**Terminal 3: cliente Go**
```powershell
go run ./cmd/client
```
Opción: `-server http://IP:PUERTO` para conectarse a otra sede.

### HTTPS opcional
```powershell
go run ./cmd/gencert              # crea certs/cert.pem y certs/key.pem (no se suben a Git)
go run ./cmd/server -cert certs/cert.pem -key certs/key.pem
go run ./cmd/client -server https://localhost:8080 -ca certs/cert.pem
```

## API del servidor

| Método y ruta | Acceso | Descripción |
|---|---|---|
| `POST /registro` | público | Crea un usuario con rol `usuario` |
| `POST /login` | público | Devuelve un token de sesión |
| `GET /imagenes` | usuario o admin | Lista las imágenes |
| `GET /imagenes/{id}` | usuario o admin | Consulta una imagen (404 si no existe) |
| `POST /imagenes` | admin | Registra una imagen |
| `PUT /imagenes/{id}` | admin | Renombra una imagen |
| `DELETE /imagenes/{id}` | admin | Elimina una imagen |

Códigos: 200/201 éxito, 400 datos inválidos, 401 no autenticado, 403 sin permiso, 404 no existe,
409 usuario duplicado, 429 cuenta bloqueada, 503 servicio de autenticación no disponible.

## Pruebas

```powershell
go test -v ./...                          # Go (modelos, almacenamiento, API, clientes)
cd auth-service; python -m pytest -v      # FastAPI (con bcrypt rápido de prueba)
python demo_hash.py                        # evidencia de bcrypt (dentro de auth-service)
powershell -ExecutionPolicy Bypass -File .\pruebas.ps1   # pruebas de seguridad de extremo a extremo
```
Si Windows bloquea `go test` ("Application Control policy"), cree una carpeta temporal y defina
`$env:GOTMPDIR` apuntando a ella antes de ejecutar.

## Seguridad
- Contraseñas con **bcrypt** (costo 12, sal aleatoria); nunca en claro ni con cifrado reversible.
- Secretos solo por variables de entorno; `.gitignore` excluye certificados, claves y `.env`.
- Autenticación con token aleatorio de 256 bits y expiración de 15 minutos.
- Autorización por rol (admin / usuario) en el servidor Go.
- Bloqueo temporal tras 5 intentos fallidos.
- Validación de entradas, límite de tamaño del cuerpo y registro de auditoría.

## Limitaciones conocidas
- Las sesiones y los usuarios del servicio FastAPI están en memoria: se pierden al reiniciarlo.
- Los metadatos (resolución) son simulados; no se almacenan archivos de imagen reales.
- Sin HTTPS el token viaja en claro: use HTTPS fuera del entorno de pruebas.
- No hay renovación ni revocación de tokens ni límite de peticiones global.

## Licencia, créditos y uso de IA
Ver `LICENSE`, `CREDITOS.md` y `USO_DE_IA.md`.
