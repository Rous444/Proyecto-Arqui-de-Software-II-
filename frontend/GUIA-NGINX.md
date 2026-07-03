# Guía: Cómo Levantar el Frontend con Nginx

## Opción 1: Docker (Recomendado para Producción)

### Paso 1: Construir el proyecto

Primero necesitas construir el proyecto para generar los archivos estáticos:

```bash
npm run build
```

Esto creará una carpeta `dist/` con los archivos listos para producción.

### Paso 2: Construir la imagen Docker

```bash
docker build \
  --build-arg VITE_MOCK_MODE=true \
  --build-arg VITE_API_BASE=http://localhost:3001 \
  --build-arg VITE_USERS_PREFIX=http://localhost:3001/api/users \
  --build-arg VITE_SEARCH_PREFIX=http://localhost:3003/api/search \
  --build-arg VITE_COURTS_PREFIX=http://localhost:3003/api/search/courts \
  --build-arg VITE_BOOKINGS_PREFIX=http://localhost:3002/api/bookings \
  --build-arg VITE_COURTS_ADMIN_PREFIX=http://localhost:3002/api/courts \
  -t frontend-reservas .
```

**Nota**: Ajusta las variables según tu configuración. Si quieres usar el backend real, cambia `VITE_MOCK_MODE=false`.

### Paso 3: Ejecutar el contenedor

```bash
docker run -d -p 3000:80 --name frontend-reservas frontend-reservas
```

El frontend estará disponible en: **http://localhost:3000**

### Detener el contenedor

```bash
docker stop frontend-reservas
docker rm frontend-reservas
```

---

## Opción 2: Preview de Vite (Más Simple para Pruebas)

Vite incluye un servidor de preview que sirve los archivos estáticos similares a Nginx:

```bash
# Primero construye el proyecto
npm run build

# Luego ejecuta el preview
npm run preview
```

Estará disponible en: **http://localhost:4173**

---

## Opción 3: Docker Compose (Si tienes el proyecto completo)

Si tienes un `docker-compose.yml` en el proyecto raíz, puedes incluir el frontend allí:

```yaml
services:
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
      args:
        VITE_MOCK_MODE: ${MOCK_MODE:-true}
        VITE_API_BASE: ${API_BASE_URL:-http://localhost:3001}
        VITE_USERS_PREFIX: ${USERS_PREFIX:-http://localhost:3001/api/users}
        VITE_SEARCH_PREFIX: ${SEARCH_PREFIX:-http://localhost:3003/api/search}
        VITE_COURTS_PREFIX: ${COURTS_PREFIX:-http://localhost:3003/api/search/courts}
        VITE_BOOKINGS_PREFIX: ${BOOKINGS_PREFIX:-http://localhost:3002/api/bookings}
        VITE_COURTS_ADMIN_PREFIX: ${COURTS_ADMIN_PREFIX:-http://localhost:3002/api/courts}
    ports:
      - "3000:80"
    depends_on:
      - users-api
      - search-api
      - bookings-api
    networks:
      - app-network
```

Luego ejecuta:

```bash
docker-compose up frontend
```

---

## Verificar que Funciona

1. Abre el navegador en la URL correspondiente
2. Deberías ver la página de Login
3. Si tienes modo mock activado, puedes hacer login con cualquier credencial

---

## Troubleshooting

### Error: "Cannot GET /"

- Normal en SPAs, React Router maneja las rutas del lado del cliente
- El `nginx.conf` ya tiene configurado el fallback a `index.html`

### Los archivos no se cargan correctamente

- Verifica que la carpeta `dist/` exista y tenga contenido
- Verifica los permisos de lectura en los archivos
- Revisa los logs de Nginx: `nginx -t` (valida configuración)

### Puerto 80 ya está en uso

- Cambia el puerto en `nginx.conf` a otro (ej: 8080)
- O detén el servicio que está usando el puerto 80

### Para cambiar el puerto en Docker:

```bash
docker run -d -p 8080:80 --name frontend-reservas frontend-reservas
```

---

## Recomendación

- **Desarrollo**: Usa `npm run dev` (servidor de desarrollo de Vite)
- **Pruebas rápidas**: Usa `npm run preview` (preview de Vite)
- **Producción**: Usa Docker con Nginx (Opción 1)

