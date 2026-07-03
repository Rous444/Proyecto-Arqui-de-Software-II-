# --- Etapa 1: build dentro del contenedor ---
FROM node:20-alpine AS build
WORKDIR /app

# Argumentos de build para variables de entorno
ARG VITE_API_BASE
ARG VITE_USERS_PREFIX
ARG VITE_SEARCH_PREFIX
ARG VITE_COURTS_PREFIX
ARG VITE_BOOKINGS_PREFIX
ARG VITE_COURTS_ADMIN_PREFIX

# Variables de entorno para Vite (se reemplazan en build time)
ENV VITE_API_BASE=${VITE_API_BASE}
ENV VITE_USERS_PREFIX=${VITE_USERS_PREFIX}
ENV VITE_SEARCH_PREFIX=${VITE_SEARCH_PREFIX}
ENV VITE_COURTS_PREFIX=${VITE_COURTS_PREFIX}
ENV VITE_BOOKINGS_PREFIX=${VITE_BOOKINGS_PREFIX}
ENV VITE_COURTS_ADMIN_PREFIX=${VITE_COURTS_ADMIN_PREFIX}

COPY package*.json ./
# usa ci si hay lockfile; si no, install
RUN sh -c 'if [ -f package-lock.json ]; then npm ci --no-audit --no-fund; else npm install --no-audit --no-fund; fi'
COPY . .
RUN npm run build

# --- Etapa 2: servir con Nginx ---
FROM nginx:alpine
COPY nginx.conf /etc/nginx/nginx.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
CMD ["nginx","-g","daemon off;"]
