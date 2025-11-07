import api from "./http";
import axios from "axios";

const p = import.meta.env.VITE_USERS_PREFIX || "/api/users";

// Crear instancia de axios si el prefijo es una URL completa
const isFullUrl = (url) => url.startsWith("http://") || url.startsWith("https://");
const usersApi = isFullUrl(p) 
  ? axios.create({
      baseURL: p,
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
    })
  : api;

// Interceptor para agregar token
usersApi.interceptors.request.use((config) => {
  const token = localStorage.getItem("jwt");
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export const login = (usernameOrEmail, password) => {
  // El backend espera email y password
  const url = isFullUrl(p) ? "/login" : `${p}/login`;
  return usersApi
    .post(url, { email: usernameOrEmail, password })
    .then((r) => r.data);
};

export const register = (userData) => {
  const url = isFullUrl(p) ? "" : p;
  return usersApi.post(url, userData).then((r) => r.data);
};

export const me = () => {
  const url = isFullUrl(p) ? "/me" : `${p}/me`;
  return usersApi.get(url).then((r) => r.data);
};
