# 📁 Estructura de Users-API - Explicación Completa

## 🏗️ Arquitectura General

Esta API sigue el patrón de **Arquitectura en Capas (Layered Architecture)**:

```
HTTP Request → Controller → Service → Repository → Database
```

Cada capa tiene una responsabilidad específica y se comunica solo con la siguiente.

---

## 📂 Estructura de Carpetas

```
users-api/
├── cmd/                    # Punto de entrada de la aplicación
├── internal/               # Código privado (no exportable)
│   ├── controllers/       # Maneja las peticiones HTTP
│   ├── domain/            # Modelos y contratos (interfaces)
│   ├── repository/        # Acceso a la base de datos
│   ├── service/           # Lógica de negocio
│   └── tests/             # Tests unitarios
├── pkg/                   # Paquetes compartidos
│   └── db/                # Conexión a la base de datos
├── Dockerfile             # Configuración para Docker
├── go.mod                 # Dependencias del proyecto
└── go.sum                 # Checksums de las dependencias
```

---

## 📄 Archivos Detallados

### 🔵 `cmd/main.go` - Punto de Entrada

**¿Qué hace?**
- Es el archivo principal que se ejecuta cuando inicias la aplicación
- Configura el servidor HTTP
- Conecta todas las capas de la aplicación
- Define las rutas (endpoints) de la API

**Funciones principales:**
1. **Inicializa la base de datos** - Conecta con MySQL
2. **Crea la tabla de usuarios** - Si no existe, la crea automáticamente
3. **Configura las rutas** - Define qué URL maneja cada función
4. **Inicia el servidor** - Escucha en el puerto 3001

**Endpoints que configura:**
- `POST /api/users` - Crear usuario
- `GET /api/users` - Listar usuarios
- `GET /api/users/{id}` - Obtener un usuario
- `PUT /api/users/{id}` - Actualizar usuario
- `DELETE /api/users/{id}` - Eliminar usuario
- `POST /api/users/login` - Autenticación
- `GET /health` - Verificar que el servidor funciona

---

### 🔵 `internal/domain/users.go` - Modelos y Contratos

**¿Qué hace?**
- Define las estructuras de datos (modelos)
- Define las interfaces (contratos) que deben cumplir las otras capas
- Es el "contrato" entre las diferentes capas

**Componentes principales:**

1. **Estructuras de datos:**
   - `User` - Representa un usuario en el sistema
   - `CreateUserRequest` - Datos para crear un usuario
   - `UpdateUserRequest` - Datos para actualizar un usuario
   - `LoginRequest` - Datos para hacer login
   - `LoginResponse` - Respuesta del login (incluye token)

2. **Interfaces (contratos):**
   - `UserRepository` - Define qué métodos debe tener el repositorio
   - `UserService` - Define qué métodos debe tener el servicio

**¿Por qué es importante?**
- Separa las definiciones de la implementación
- Permite cambiar la implementación sin afectar otras partes
- Facilita hacer tests (puedes usar mocks)

---

### 🔵 `internal/repository/users_repository.go` - Acceso a Datos

**¿Qué hace?**
- Implementa todas las operaciones con la base de datos MySQL
- Es la única capa que "habla" directamente con la base de datos
- Traduce las operaciones de negocio a queries SQL

**Métodos principales:**

1. **Create(user)** - Inserta un nuevo usuario en la base de datos
   ```sql
   INSERT INTO users (email, password, ...) VALUES (...)
   ```

2. **GetByID(id)** - Busca un usuario por su ID
   ```sql
   SELECT * FROM users WHERE id = ?
   ```

3. **GetByEmail(email)** - Busca un usuario por su email
   ```sql
   SELECT * FROM users WHERE email = ?
   ```

4. **Update(id, user)** - Actualiza los datos de un usuario
   ```sql
   UPDATE users SET name = ?, email = ? WHERE id = ?
   ```

5. **Delete(id)** - Elimina un usuario de la base de datos
   ```sql
   DELETE FROM users WHERE id = ?
   ```

6. **List()** - Obtiene todos los usuarios
   ```sql
   SELECT * FROM users ORDER BY created_at DESC
   ```

**¿Por qué existe?**
- Separa la lógica de negocio de los detalles de la base de datos
- Si cambias de PostgreSQL a MySQL, solo cambias este archivo
- Facilita hacer tests (puedes usar un mock)

---

### 🔵 `internal/service/users_service.go` - Lógica de Negocio

**¿Qué hace?**
- Contiene toda la lógica de negocio de la aplicación
- Valida los datos antes de guardarlos
- Encripta contraseñas
- Genera tokens JWT para autenticación
- NO sabe nada de HTTP ni de base de datos directamente

**Funciones principales:**

1. **CreateUser(req)** - Crea un usuario
   - ✅ Valida que el email no esté vacío
   - ✅ Valida que la contraseña tenga al menos 6 caracteres
   - ✅ Verifica que el email no esté ya registrado
   - ✅ Encripta la contraseña con bcrypt
   - ✅ Asigna rol por defecto si no se especifica
   - ✅ Valida que el rol sea válido (user, admin, owner)

2. **Login(req)** - Autentica un usuario
   - ✅ Verifica que el email y contraseña no estén vacíos
   - ✅ Busca el usuario por email
   - ✅ Compara la contraseña con el hash guardado
   - ✅ Genera un token JWT si las credenciales son correctas

3. **GetUserByID(id)** - Obtiene un usuario
   - ✅ Verifica que el usuario exista
   - ✅ Oculta la contraseña en la respuesta

4. **UpdateUser(id, req)** - Actualiza un usuario
   - ✅ Verifica que el usuario exista
   - ✅ Valida que el nuevo email no esté en uso
   - ✅ Solo actualiza los campos proporcionados

5. **DeleteUser(id)** - Elimina un usuario
   - ✅ Verifica que el usuario exista antes de eliminar

**Funciones auxiliares:**
- `hashPassword()` - Encripta contraseñas con bcrypt
- `checkPassword()` - Verifica si una contraseña coincide con un hash
- `generateToken()` - Genera tokens JWT para autenticación

**¿Por qué existe?**
- Centraliza toda la lógica de negocio
- El Controller solo recibe HTTP, el Service hace la lógica
- Facilita reutilizar la lógica en otros lugares
- Facilita hacer tests

---

### 🔵 `internal/controllers/users_controller.go` - Manejo de HTTP

**¿Qué hace?**
- Maneja las peticiones HTTP entrantes
- Extrae datos del request (JSON, parámetros de URL)
- Llama al servicio para procesar la lógica
- Devuelve respuestas HTTP (JSON, códigos de estado)

**Métodos principales:**

1. **CreateUser(w, r)** - Maneja `POST /api/users`
   - Lee el JSON del body de la petición
   - Llama a `service.CreateUser()`
   - Devuelve el usuario creado o un error

2. **GetUser(w, r)** - Maneja `GET /api/users/{id}`
   - Extrae el ID de la URL
   - Llama a `service.GetUserByID()`
   - Devuelve el usuario o un error 404

3. **ListUsers(w, r)** - Maneja `GET /api/users`
   - Llama a `service.ListUsers()`
   - Devuelve la lista de usuarios

4. **UpdateUser(w, r)** - Maneja `PUT /api/users/{id}`
   - Extrae el ID de la URL
   - Lee el JSON del body
   - Llama a `service.UpdateUser()`
   - Devuelve el usuario actualizado

5. **DeleteUser(w, r)** - Maneja `DELETE /api/users/{id}`
   - Extrae el ID de la URL
   - Llama a `service.DeleteUser()`
   - Devuelve un mensaje de éxito

6. **Login(w, r)** - Maneja `POST /api/users/login`
   - Lee el email y contraseña del body
   - Llama a `service.Login()`
   - Devuelve el token JWT y datos del usuario

**Funciones auxiliares:**
- `respondWithJSON()` - Envía una respuesta JSON
- `respondWithError()` - Envía un error en formato JSON

**¿Por qué existe?**
- Separa las preocupaciones de HTTP de la lógica de negocio
- El Service no sabe nada de HTTP, solo procesa datos
- Facilita cambiar de framework HTTP sin afectar el negocio

---

### 🔵 `pkg/db/connection.go` - Conexión a Base de Datos

**¿Qué hace?**
- Maneja la conexión a PostgreSQL
- Configura la conexión usando variables de entorno
- Proporciona una función para cerrar la conexión

**Funciones principales:**

1. **InitDB()** - Inicializa la conexión
   - Lee variables de entorno (DB_HOST, DB_PORT, etc.)
   - Conecta con PostgreSQL
   - Verifica que la conexión funcione (Ping)
   - Guarda la conexión en una variable global `DB`

2. **CloseDB()** - Cierra la conexión
   - Se llama cuando la aplicación se cierra
   - Libera los recursos

**Variables de entorno que lee:**
- `DB_HOST` - Host de PostgreSQL (default: localhost)
- `DB_PORT` - Puerto de PostgreSQL (default: 5432)
- `DB_USER` - Usuario de PostgreSQL (default: admin)
- `DB_PASSWORD` - Contraseña de PostgreSQL (default: password123)
- `DB_NAME` - Nombre de la base de datos (default: sports_reservations)

**¿Por qué existe?**
- Centraliza la configuración de la base de datos
- Todos los repositorios usan la misma conexión
- Facilita cambiar la configuración sin tocar el código

---

### 🔵 `internal/tests/users_service_test.go` - Tests

**¿Qué hace?**
- Contiene tests unitarios para verificar que el código funciona
- Prueba las funciones principales del servicio
- Incluye un mock del repositorio para tests sin base de datos

**Tests incluidos:**
- `TestCreateUser` - Prueba la creación de usuarios
- `TestGetUserByID` - Prueba obtener usuarios por ID
- `TestLogin` - Prueba el login
- `TestUpdateUser` - Prueba actualizar usuarios
- `TestDeleteUser` - Prueba eliminar usuarios
- `TestHashPassword` - Prueba el encriptado de contraseñas
- `TestCheckPassword` - Prueba la verificación de contraseñas

**¿Por qué es importante?**
- Verifica que el código funciona correctamente
- Detecta errores antes de desplegar
- Facilita refactorizar con confianza

---

### 🔵 `go.mod` y `go.sum` - Dependencias

**¿Qué hace?**
- `go.mod` - Lista todas las dependencias del proyecto
- `go.sum` - Verifica la integridad de las dependencias

**Dependencias principales:**
- `github.com/gorilla/mux` - Router HTTP (para manejar rutas)
- `github.com/lib/pq` - Driver de PostgreSQL
- `golang.org/x/crypto` - Para encriptar contraseñas (bcrypt)
- `github.com/golang-jwt/jwt/v5` - Para generar tokens JWT

---

### 🔵 `Dockerfile` - Configuración Docker

**¿Qué hace?**
- Define cómo construir la imagen Docker de la aplicación
- Tiene dos etapas:
  1. **Build** - Compila la aplicación Go
  2. **Runtime** - Crea una imagen pequeña con solo el binario

**¿Por qué existe?**
- Permite empaquetar la aplicación en un contenedor
- Facilita desplegar la aplicación en cualquier servidor
- Asegura que funcione igual en todos los ambientes

---

## 🔄 Flujo de una Petición Completa

Ejemplo: Crear un usuario (`POST /api/users`)

1. **Cliente envía petición HTTP**
   ```
   POST http://localhost:3001/api/users
   Body: {"email": "test@example.com", "password": "123456", ...}
   ```

2. **`cmd/main.go`** recibe la petición y la enruta a `CreateUser`

3. **`controllers/users_controller.go`** → `CreateUser()`
   - Lee el JSON del body
   - Valida el formato

4. **`service/users_service.go`** → `CreateUser()`
   - Valida que el email no esté vacío
   - Valida que la contraseña tenga 6+ caracteres
   - Verifica que el email no exista
   - Encripta la contraseña

5. **`repository/users_repository.go`** → `Create()`
   - Ejecuta SQL: `INSERT INTO users ...`
   - Guarda en PostgreSQL

6. **Respuesta vuelve por las capas:**
   - Repository retorna el usuario con ID
   - Service oculta la contraseña
   - Controller convierte a JSON
   - Cliente recibe: `{"id": 1, "email": "test@example.com", ...}`

---

## 📊 Resumen Visual

```
┌─────────────────────────────────────────────────┐
│  HTTP Request (Postman, Frontend, etc.)         │
└──────────────────┬──────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────────┐
│  CONTROLLER (users_controller.go)               │
│  - Recibe HTTP                                  │
│  - Extrae datos del request                    │
│  - Devuelve respuestas HTTP                    │
└──────────────────┬──────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────────┐
│  SERVICE (users_service.go)                     │
│  - Lógica de negocio                           │
│  - Validaciones                                 │
│  - Encriptación                                 │
│  - Generación de tokens                         │
└──────────────────┬──────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────────┐
│  REPOSITORY (users_repository.go)               │
│  - Operaciones SQL                              │
│  - Acceso a base de datos                       │
└──────────────────┬──────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────────┐
│  DATABASE (MySQL)                               │
│  - Almacenamiento persistente                  │
└─────────────────────────────────────────────────┘
```

---

## 🎯 Principios de Diseño Aplicados

1. **Separación de Responsabilidades** - Cada capa hace una cosa
2. **Inversión de Dependencias** - Las capas dependen de interfaces, no de implementaciones
3. **Single Responsibility** - Cada función hace una sola cosa
4. **DRY (Don't Repeat Yourself)** - El código se reutiliza

---

## ✅ Ventajas de Esta Estructura

- ✅ **Fácil de mantener** - Cada archivo tiene un propósito claro
- ✅ **Fácil de testear** - Puedes testear cada capa por separado
- ✅ **Fácil de escalar** - Puedes cambiar una capa sin afectar otras
- ✅ **Fácil de entender** - El flujo es claro y predecible

