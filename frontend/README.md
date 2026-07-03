# Frontend - Sistema de Reservas de Canchas Deportivas

Este es el frontend del sistema de reservas, desarrollado con React y Vite.

## Configuración Docker

El frontend está configurado para ejecutarse en un contenedor Docker usando Nginx para servir los archivos estáticos.

## Variables de Entorno

En el archivo `.env` configura las siguientes variables:

- `VITE_API_BASE`: URL base de los servicios backend
- `VITE_USERS_PREFIX`: Prefijo de ruta para el microservicio de usuarios
- `VITE_SEARCH_PREFIX`: Prefijo de ruta para el microservicio de búsqueda
- `VITE_COURTS_PREFIX`: Prefijo de ruta para el microservicio de canchas

## Construcción y Ejecución

### Desarrollo local

```bash
npm install
npm run dev
```

### Construcción para producción

```bash
npm run build
```

### Docker

```bash
# Construir la imagen
docker build -t frontend-reservas .

# Ejecutar el contenedor
docker run -p 80:80 frontend-reservas
```

## Docker Compose

El frontend debe estar incluido en el `docker-compose.yml` del proyecto raíz junto con los microservicios del backend. Ejemplo de configuración:

```yaml
services:
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
    ports:
      - "3000:80"
    environment:
      - VITE_API_BASE=http://localhost:3001
      - VITE_USERS_PREFIX=http://localhost:3001/api/users
      - VITE_SEARCH_PREFIX=http://localhost:3003/api/search
      - VITE_COURTS_PREFIX=http://localhost:3003/api/search/courts
      - VITE_BOOKINGS_PREFIX=http://localhost:3002/api/bookings
      - VITE_COURTS_ADMIN_PREFIX=http://localhost:3002/api/courts
    depends_on:
      - users-api
      - search-api
      - bookings-api
    networks:
      - app-network
```

**Nota**: Las variables de entorno VITE\_\* deben establecerse en tiempo de construcción (build), no en tiempo de ejecución. Para producción, considera usar un script de entrada que genere el archivo de configuración basado en variables de entorno.

## Comunicación HTTP/JSON

El frontend está configurado para:

- Enviar todas las peticiones HTTP con `Content-Type: application/json`
- Esperar respuestas en formato JSON (`Accept: application/json`)
- Usar el protocolo HTTP estándar para todas las comunicaciones con el backend

Todas las llamadas a la API se realizan a través de Axios con interceptores configurados para:

- Enviar el token JWT en el header `Authorization: Bearer <token>`
- Manejar errores 401 (no autorizado) redirigiendo al login
- Asegurar que todos los request bodies sean JSON

