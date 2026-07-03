# Configuración del Frontend - Sistema de Reservas

## Variables de Entorno Requeridas

El frontend requiere las siguientes variables de entorno que deben configurarse en tiempo de BUILD (no runtime):

### Variables VITE\_\*

- `VITE_API_BASE`: URL base de los servicios backend

  - Ejemplo: `http://users-api:3001` (desde contenedores Docker)
  - Ejemplo: `http://localhost:3001` (desarrollo local)

- `VITE_USERS_PREFIX`: Prefijo de ruta para el microservicio de usuarios

  - Ejemplo: `/api/users`

- `VITE_SEARCH_PREFIX`: Prefijo de ruta para el microservicio de búsqueda

  - Ejemplo: `/api/search`

- `VITE_COURTS_PREFIX`: Prefijo de ruta para el microservicio de canchas
  - Ejemplo: `http://localhost:3003/api/search/courts`

## Configuración para Docker Compose

Las variables deben pasarse como build args en el docker-compose.yml:

```yaml
frontend:
  build:
    context: ./frontend
    dockerfile: Dockerfile
    args:
      VITE_API_BASE: ${API_BASE_URL:-http://localhost:3001}
      VITE_USERS_PREFIX: ${USERS_PREFIX:-http://localhost:3001/api/users}
      VITE_SEARCH_PREFIX: ${SEARCH_PREFIX:-http://localhost:3003/api/search}
      VITE_COURTS_PREFIX: ${COURTS_PREFIX:-http://localhost:3003/api/search/courts}
      VITE_BOOKINGS_PREFIX: ${BOOKINGS_PREFIX:-http://localhost:3002/api/bookings}
      VITE_COURTS_ADMIN_PREFIX: ${COURTS_ADMIN_PREFIX:-http://localhost:3002/api/courts}
```

## Comunicación HTTP/JSON

El frontend está configurado para:

✅ **Enviar todas las peticiones con**:

- `Content-Type: application/json`
- `Accept: application/json`
- `Authorization: Bearer <token>` (cuando hay sesión activa)

✅ **Esperar respuestas en formato JSON**

✅ **Usar protocolo HTTP estándar** para todas las comunicaciones

### Ejemplo de Request

```json
POST /api/users/login
Content-Type: application/json
Accept: application/json

{
  "username_or_email": "usuario@example.com",
  "password": "password123"
}
```

### Ejemplo de Response

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

## Construcción Local

Para desarrollo local, crea un archivo `.env` en la raíz del frontend:

```env
VITE_API_BASE=http://localhost:3001
VITE_USERS_PREFIX=http://localhost:3001/api/users
VITE_SEARCH_PREFIX=http://localhost:3003/api/search
VITE_COURTS_PREFIX=http://localhost:3003/api/search/courts
VITE_BOOKINGS_PREFIX=http://localhost:3002/api/bookings
VITE_COURTS_ADMIN_PREFIX=http://localhost:3002/api/courts
```

Luego ejecuta:

```bash
npm install
npm run dev
```

## Construcción Docker

```bash
docker build \
  --build-arg VITE_API_BASE=http://localhost:3001 \
  --build-arg VITE_USERS_PREFIX=http://localhost:3001/api/users \
  --build-arg VITE_SEARCH_PREFIX=http://localhost:3003/api/search \
  --build-arg VITE_COURTS_PREFIX=http://localhost:3003/api/search/courts \
  --build-arg VITE_BOOKINGS_PREFIX=http://localhost:3002/api/bookings \
  --build-arg VITE_COURTS_ADMIN_PREFIX=http://localhost:3002/api/courts \
  -t frontend-reservas .
```

