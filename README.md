# Sistema de Reservas de Canchas Deportivas

## Descripción
Sistema de reservas para canchas de fútbol, tenis y pádel con arquitectura de microservicios.

## Arquitectura
- **users-api**: Gestión de usuarios, autenticación y roles
- **bookings-api**: Gestión de reservas y validación de disponibilidad
- **search-api**: Búsqueda y filtrado de canchas
- **frontend**: Interfaz de usuario web
- **api-gateway**: Punto de entrada único para todos los microservicios

## Estructura del Proyecto
```
├── microservices/
│   ├── users-api/
│   ├── bookings-api/
│   ├── search-api/
│   └── api-gateway/
├── frontend/
├── shared/
├── infrastructure/
├── docs/
└── scripts/
```

## Tecnologías
- Backend: Node.js/Express, TypeScript
- Base de datos: PostgreSQL, Redis
- Frontend: React, TypeScript
- Infraestructura: Docker, Docker Compose
- Monitoreo: Prometheus, Grafana

## Instalación y Ejecución
Ver documentación en `docs/` para instrucciones detalladas.