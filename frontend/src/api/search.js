import api from "./http";
import axios from "axios";

const p = import.meta.env.VITE_SEARCH_PREFIX || "/api/search";

// Crear instancia de axios si el prefijo es una URL completa
const isFullUrl = (url) => url.startsWith("http://") || url.startsWith("https://");
const searchApi = isFullUrl(p)
  ? axios.create({
      baseURL: p,
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
    })
  : api;

// Interceptor para agregar token
searchApi.interceptors.request.use((config) => {
  const token = localStorage.getItem("jwt");
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

//arma los parametros y solo incluye q si tiene valor real
const buildParams = (q, params = {}) => {
  const out = { ...params };
  if (q != null) {
    const tq = String(q).trim();
    if (tq !== "") out.q = tq;
  }
  return out;
};

export const searchCourts = (q, params) => {
  const url = isFullUrl(p) ? "" : p;
  return searchApi.get(url, { params: buildParams(q, params) }).then((r) => r.data);
};
