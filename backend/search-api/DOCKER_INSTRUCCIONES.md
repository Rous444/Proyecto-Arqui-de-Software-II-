# 🐳 Guía para Levantar Search API en Docker

## 📋 Requisitos Previos

- Docker Desktop instalado y corriendo
- Docker Compose instalado
- Al menos 4GB de RAM disponible (para SolR, RabbitMQ, Memcached)

---

## 🚀 Pasos para Levantar la API

### 1. Navegar al directorio backend

```bash
cd C:\ArquiSoft2\Proyecto-Arqui-de-Software-II-\backend
```

### 2. Verificar que MySQL esté corriendo

La search-api necesita que MySQL esté activo:

```bash
docker-compose ps mysql
```

Si no está corriendo, inícialo primero:

```bash
docker-compose up -d mysql
```

### 3. Levantar todos los servicios necesarios

```bash
docker-compose up -d solr rabbitmq memcached search-api
```

Este comando levantará:
- **SolR** (puerto 8983) - Motor de búsqueda
- **RabbitMQ** (puertos 5672, 15672) - Message broker
- **Memcached** (puerto 11211) - Caché distribuida
- **Search API** (puerto 3003) - API de búsqueda

### 4. Verificar que todos los servicios estén corriendo

```bash
docker-compose ps
```

Deberías ver todos los servicios con estado "Up" y "healthy".

### 5. Ver logs de la API

```bash
docker-compose logs -f search-api
```

Busca mensajes como:
- "Conexión a la base de datos MySQL establecida exitosamente"
- "Caché inicializada (CCache local + Memcached distribuida)"
- "Consumidor RabbitMQ iniciado"
- "Servidor iniciado en el puerto 3003"

---

## 🔧 Comandos Útiles

### Ver estado de todos los servicios

```bash
docker-compose ps
```

### Ver logs de un servicio específico

```bash
# Logs de search-api
docker-compose logs search-api

# Logs de SolR
docker-compose logs solr

# Logs de RabbitMQ
docker-compose logs rabbitmq

# Logs en tiempo real
docker-compose logs -f search-api
```

### Detener servicios

```bash
# Detener solo search-api
docker-compose stop search-api

# Detener todos los servicios
docker-compose stop

# Detener y eliminar contenedores
docker-compose down
```

### Reiniciar servicios

```bash
# Reiniciar search-api
docker-compose restart search-api

# Reiniciar todos
docker-compose restart
```

### Reconstruir la imagen

Si haces cambios en el código:

```bash
docker-compose build search-api
docker-compose up -d search-api
```

### Ver logs de SolR

```bash
docker-compose logs solr
```

### Verificar que SolR esté funcionando

```bash
curl http://localhost:8983/solr/admin/ping
```

O abre en el navegador: `http://localhost:8983/solr/#/`

### Acceder a RabbitMQ Management UI

Abre en el navegador: `http://localhost:15672`

- Usuario: `guest`
- Contraseña: `guest`

---

## 🧪 Probar la API

### Health Check

```bash
curl http://localhost:3003/health
```

### Buscar canchas

```bash
curl "http://localhost:3003/api/search/courts?page=1&limit=10"
```

### Buscar con filtros

```bash
curl "http://localhost:3003/api/search/courts?sport_type=football&location=Santiago&page=1&limit=10"
```

---

## ⚠️ Solución de Problemas

### Error: "SolR no está disponible"

1. Verifica que SolR esté corriendo:
   ```bash
   docker-compose ps solr
   ```

2. Verifica los logs:
   ```bash
   docker-compose logs solr
   ```

3. SolR puede tardar 30-60 segundos en iniciar completamente.

### Error: "RabbitMQ connection refused"

1. Verifica que RabbitMQ esté corriendo:
   ```bash
   docker-compose ps rabbitmq
   ```

2. Verifica los logs:
   ```bash
   docker-compose logs rabbitmq
   ```

### Error: "Memcached connection failed"

1. Verifica que Memcached esté corriendo:
   ```bash
   docker-compose ps memcached
   ```

2. La API continuará funcionando solo con caché local si Memcached falla.

### Error: "MySQL connection refused"

1. Asegúrate de que MySQL esté corriendo:
   ```bash
   docker-compose up -d mysql
   ```

2. Espera a que MySQL esté "healthy" antes de levantar search-api.

### Reconstruir todo desde cero

```bash
# Detener y eliminar todo
docker-compose down -v

# Reconstruir e iniciar
docker-compose up -d --build
```

---

## 📊 Verificar Servicios

### SolR Admin UI

```
http://localhost:8983/solr/#/
```

Desde aquí puedes:
- Ver el core "courts"
- Consultar documentos indexados
- Probar búsquedas

### RabbitMQ Management

```
http://localhost:15672
Usuario: guest
Contraseña: guest
```

Desde aquí puedes:
- Ver las colas
- Ver mensajes en tránsito
- Monitorear el consumidor

---

## 🎯 Orden Recomendado de Inicio

1. **MySQL** (base de datos)
2. **SolR** (motor de búsqueda)
3. **RabbitMQ** (message broker)
4. **Memcached** (caché)
5. **Search API** (aplicación)

Todos deberían iniciarse automáticamente con:

```bash
docker-compose up -d
```

O específicamente:

```bash
docker-compose up -d mysql solr rabbitmq memcached search-api
```

---

## 📝 Notas Importantes

- **Primera vez**: SolR puede tardar 1-2 minutos en crear el core y configurar el schema
- **Memoria**: Asegúrate de tener suficiente RAM (SolR usa ~512MB por defecto)
- **Puertos**: Verifica que los puertos 3003, 8983, 5672, 15672, 11211 no estén ocupados
- **Caché**: Si Memcached falla, la API usa solo caché local (go-cache)

---

## ✅ Verificación Final

Una vez que todo esté corriendo, verifica:

1. ✅ Health check responde: `curl http://localhost:3003/health`
2. ✅ SolR responde: `curl http://localhost:8983/solr/admin/ping`
3. ✅ RabbitMQ Management UI accesible: `http://localhost:15672`
4. ✅ Logs de search-api muestran "Servidor iniciado"

¡Listo! La API está funcionando con SolR, RabbitMQ y Memcached. 🎉

