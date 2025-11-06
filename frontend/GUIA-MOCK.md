# Guía: Probar el Frontend sin Backend (Modo Mock)

El frontend ahora tiene un **modo mock** que te permite probar todas las funcionalidades sin necesidad de tener el backend corriendo.

## 🚀 Cómo Activar el Modo Mock

### Paso 1: Crear archivo `.env`

Crea un archivo `.env` en la raíz del proyecto con:

```env
VITE_MOCK_MODE=true
VITE_API_BASE=http://localhost:8000
VITE_USERS_PREFIX=/api/users
VITE_SEARCH_PREFIX=/api/search
VITE_COURTS_PREFIX=/api/courts
```

### Paso 2: Instalar dependencias (si no lo has hecho)

```bash
npm install
```

### Paso 3: Levantar el servidor de desarrollo

```bash
npm run dev
```

¡Listo! El frontend estará corriendo en **http://localhost:5173** con datos mock.

---

## 🎮 Funcionalidades Disponibles en Modo Mock

### ✅ Login

- **Cualquier usuario y contraseña funcionarán**
- Ejemplo: `usuario` / `password123`
- Para probar como admin, usa cualquier credencial que contenga "admin" (ej: `admin` / `password`)

### ✅ Registro

- Puedes registrarte con cualquier datos
- No se validará nada, solo se simulará la creación

### ✅ Buscar Canchas

- Verás 5 canchas de ejemplo
- Puedes buscar por nombre, ciudad o deporte
- La paginación funciona correctamente

### ✅ Ver Detalles de Cancha

- Clic en "Ver Detalles" en cualquier cancha
- Verás información completa y horarios disponibles (8:00 - 22:00) para los próximos 7 días

### ✅ Crear Reserva

- Desde la página de detalles, puedes reservar cualquier horario
- Te redirigirá a la página de éxito

### ✅ Mis Reservas

- Verás 2 reservas de ejemplo
- Puedes hacer clic en "Ver cancha" para ver los detalles

### ✅ Panel de Administración

- Para acceder, haz login con credenciales que contengan "admin"
- Podrás ver todas las reservas
- Podrás actualizar y eliminar reservas

---

## 📝 Datos Mock Disponibles

### Canchas

- Cancha de Fútbol 5 - Centro ($2500/h)
- Cancha de Tenis - Parque ($2000/h)
- Cancha de Fútbol 11 - Norte ($5000/h)
- Cancha de Básquet - SportClub ($3000/h)
- Cancha de Paddle - Sur ($1800/h)

### Reservas de Ejemplo

- Reserva 1: Cancha de Fútbol 5, 15/01/2025, 18:00-19:00
- Reserva 2: Cancha de Tenis, 16/01/2025, 10:00-11:00

### Usuarios

- **Usuario normal**: cualquier credencial (excepto admin)
- **Admin**: credenciales que contengan "admin"

---

## 🔄 Cambiar entre Modo Mock y Backend Real

### Para usar Mock:

```env
VITE_MOCK_MODE=true
```

### Para usar Backend Real:

```env
VITE_MOCK_MODE=false
# o simplemente elimina la variable
```

**Importante**: Si cambias las variables de entorno, **reinicia el servidor de desarrollo** (Ctrl+C y luego `npm run dev`).

---

## ⚠️ Notas Importantes

1. **Las reservas se guardan en memoria**: Si recargas la página, las nuevas reservas desaparecerán. Las reservas de ejemplo siempre estarán.

2. **El token se guarda en localStorage**: Puedes cerrar sesión manualmente desde el botón "Cerrar Sesión".

3. **Los datos mock son estáticos**: No hay persistencia real, pero puedes probar todos los flujos de la aplicación.

4. **Para probar como admin**: Usa cualquier credencial que contenga "admin" en el login (ej: `admin`, `admin123`, `testadmin`).

---

### Quiero ver más datos

- Edita `src/api/mockData.js` para agregar más canchas o reservas
- Los cambios se reflejarán al recargar la página
