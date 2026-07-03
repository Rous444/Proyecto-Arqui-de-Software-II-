# Guía de Integración Backend-Frontend

Este documento explica cómo está integrado el backend con el frontend y cómo ejecutar el proyecto completo.

## Arquitectura

El proyecto está compuesto por:

### Backend (Microservicios en Go)

- **users-api** (Puerto 3001): Gestión de usuarios y autenticación
- **bookings-api** (Puerto 3002): Gestión de reservas
- **search-api** (Puerto 3003): Búsqueda de canchas con SolR

### Frontend (React + Vite)

- Aplicación React que consume las APIs del backend
- Puerto 5173 (desarrollo) o 80 (producción Docker)

## Configuración

### Variables de Entorno del Frontend

El frontend necesita las siguientes variables de entorno (configuradas en tiempo de build):

- `VITE_API_BASE`: URL base para las APIs (por defecto: `http://localhost:3001`)
- `VITE_USERS_PREFIX`: Prefijo para users-api (por defecto: `/api/users`)
- `VITE_SEARCH_PREFIX`: Prefijo para search-api (por defecto: `/api/search`)
- `VITE_COURTS_PREFIX`: Prefijo para canchas (por defecto: `/api/search/courts`)
- `VITE_BOOKINGS_PREFIX`: Prefijo para bookings-api (por defecto: `/api/bookings`)

### Endpoints del Backend

#### Users API (Puerto 3001)

- `POST /api/users` - Crear usuario (registro)
- `POST /api/users/login` - Login (retorna JWT)
- `GET /api/users/me` - Obtener usuario actual (requiere autenticación)
- `GET /api/users/{id}` - Obtener usuario por ID
- `PUT /api/users/{id}` - Actualizar usuario
- `DELETE /api/users/{id}` - Eliminar usuario
- `GET /api/users` - Listar todos los usuarios (solo admin)

#### Bookings API (Puerto 3002)

- `POST /api/bookings` - Crear reserva
- `GET /api/bookings` - Listar todas las reservas
- `GET /api/bookings/{id}` - Obtener reserva por ID
- `PUT /api/bookings/{id}` - Actualizar reserva
- `DELETE /api/bookings/{id}` - Eliminar reserva

#### Search API (Puerto 3003)

- `GET /api/search/courts` - Buscar canchas
- `GET /api/search/courts/{id}` - Obtener cancha por ID
- `GET /api/search/courts/sport/{sportType}` - Canchas por tipo de deporte

## CORS

Todos los servicios de backend tienen CORS habilitado para permitir requests desde el frontend.

## Autenticación

El frontend usa JWT tokens almacenados en `localStorage` con la clave `jwt`. Los tokens se envían en el header `Authorization: Bearer <token>`.

## Ejecución

### Opción 1: Docker Compose (Recomendado)

```bash
# Desde la raíz del proyecto
docker-compose up --build
```

Esto levantará:

- MySQL (puerto 3307)
- MongoDB (puerto 27017)
- SolR (puerto 8983)
- RabbitMQ (puertos 5672, 15672)
- Memcached (puerto 11211)
- users-api (puerto 3001)
- bookings-api (puerto 3002)
- search-api (puerto 3003)
- frontend (puerto 5173)

### Opción 2: Desarrollo Local

#### Backend

```bash
# Terminal 1: Users API
cd backend/users-api
go run cmd/main.go

# Terminal 2: Bookings API
cd backend/bookings-api
go run cmd/main.go

# Terminal 3: Search API
cd backend/search-api
go run cmd/main.go
```

#### Frontend

```bash
cd frontend
cp .env.example .env
# Editar .env con las URLs correctas
npm install
npm run dev
```

## Cambios Realizados para la Integración

1. **CORS agregado** a todos los servicios de backend
2. **Endpoint `/me`** creado en users-api para obtener el usuario actual
3. **API de bookings** creada en el frontend (`frontend/src/api/bookings.js`)
4. **Páginas actualizadas** para usar la nueva API de bookings:
   - `Detail.jsx` - Crear reservas
   - `MyActions.jsx` - Ver reservas del usuario
   - `AdminPanel.jsx` - Administrar todas las reservas
5. **Docker Compose** actualizado para incluir todos los servicios
6. **Formato de login** corregido para usar `email` en lugar de `username_or_email`

## Notas Importantes

- El frontend necesita que los servicios de backend estén corriendo antes de iniciar
- Las variables de entorno del frontend se configuran en tiempo de build (no runtime)
- Para desarrollo local sin Docker, asegúrate de que las URLs en `.env` apunten a los servicios correctos
- El formato de fechas enviado al backend debe ser ISO 8601 (ej: `2024-01-15T10:00:00Z`)
- Registrar un admin con código supersecreto123 en el registro
