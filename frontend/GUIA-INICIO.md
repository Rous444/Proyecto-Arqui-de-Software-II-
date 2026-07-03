# Guía Rápida - Cómo Levantar el Frontend

## Opción 1: Desarrollo Local (Recomendado para probar)

### Paso 1: Instalar dependencias

```bash
npm install
```

### Paso 2: Configurar variables de entorno

Crea un archivo `.env` en la raíz del proyecto (puedes copiar `.env.example`):

Luego ajusta los valores según tu backend:

```env
VITE_API_BASE=http://localhost:3001
VITE_USERS_PREFIX=http://localhost:3001/api/users
VITE_SEARCH_PREFIX=http://localhost:3003/api/search
VITE_COURTS_PREFIX=http://localhost:3003/api/search/courts
VITE_BOOKINGS_PREFIX=http://localhost:3002/api/bookings
VITE_COURTS_ADMIN_PREFIX=http://localhost:3002/api/courts
```

### Paso 3: Levantar el servidor de desarrollo

```bash
npm run dev
```

El frontend estará disponible en: **http://localhost:5173** (puerto por defecto de Vite)

---

## Opción 2: Probar la versión de producción (build local)

### Paso 1: Construir el proyecto

```bash
npm run build
```

### Paso 2: Previsualizar el build

```bash
npm run preview
```

Estará disponible en: **http://localhost:4173**

**Nota**: Recuerda configurar las variables de entorno antes de hacer el build.

---

## Opción 3: Docker (si tienes el backend corriendo)

### Opción 3a: Build manual con Docker

```bash
# Construir la imagen
docker build \
  --build-arg VITE_API_BASE=http://localhost:3001 \
  --build-arg VITE_USERS_PREFIX=http://localhost:3001/api/users \
  --build-arg VITE_SEARCH_PREFIX=http://localhost:3003/api/search \
  --build-arg VITE_COURTS_PREFIX=http://localhost:3003/api/search/courts \
  --build-arg VITE_BOOKINGS_PREFIX=http://localhost:3002/api/bookings \
  --build-arg VITE_COURTS_ADMIN_PREFIX=http://localhost:3002/api/courts \
  -t frontend-reservas .

# Ejecutar el contenedor
docker run -p 3000:80 frontend-reservas
```

Estará disponible en: **http://localhost:3000**

### Opción 3b: Docker Compose (si tienes docker-compose.yml en el proyecto raíz)

Asegúrate de que el `docker-compose.yml` incluya el servicio frontend con las variables configuradas, luego:

```bash
docker-compose up frontend
```

---

## Verificar que funciona

1. Abre el navegador en la URL indicada
2. Deberías ver la página de Login
3. Intenta registrarte o hacer login (necesitas tener el backend corriendo)

---

## Resolución de Problemas

### Error: "Cannot GET /"

- Normal en desarrollo local, React Router maneja las rutas del lado del cliente

### Error: "Network Error" o "CORS Error"

- Verifica que el backend esté corriendo
- Verifica que `VITE_API_BASE` apunte a la URL correcta del backend
- Asegúrate de que el backend tenga CORS configurado para permitir requests desde el frontend

### Error: "VITE_API_BASE is not defined"

- Asegúrate de que el archivo `.env` exista y tenga las variables configuradas
- Reinicia el servidor de desarrollo después de crear/modificar `.env`

### Las variables no se aplican

- Las variables de Vite solo se leen en tiempo de build
- Si cambias `.env`, reinicia el servidor: `Ctrl+C` y luego `npm run dev` nuevamente

---

## Desarrollo Local Completo (Frontend + Backend)

Si tienes los servicios backend corriendo en `localhost:3001`, `localhost:3002` y `localhost:3003`, simplemente:

```bash
# Terminal 1: Backend (en otro directorio)
# ... tu comando para levantar el backend ...

# Terminal 2: Frontend
cd frontend
npm install
cp .env.example .env
npm run dev
```

