import api from "./http";
import axios from "axios";

const p =
  import.meta.env.VITE_COURTS_PREFIX || "http://localhost:3003/api/search/courts";

// Crear instancia de axios si el prefijo es una URL completa
const isFullUrl = (url) => url.startsWith("http://") || url.startsWith("https://");
const courtsApi = isFullUrl(p)
  ? axios.create({
      baseURL: p,
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
    })
  : api;

// Interceptor para agregar token
courtsApi.interceptors.request.use((config) => {
  const token = localStorage.getItem("jwt");
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export const getCourt = (id) => {
  const url = isFullUrl(p) ? `/${id}` : `${p}/${id}`;
  return courtsApi.get(url).then((r) => r.data);
};

export const reserve = (payload) => {
  const url = isFullUrl(p) ? "/reservations" : `${p}/reservations`;
  return courtsApi.post(url, payload).then((r) => r.data);
};

export const availability = (id, body) => {
  const url = isFullUrl(p) ? `/${id}/action/availability` : `${p}/${id}/action/availability`;
  return courtsApi.post(url, body).then((r) => r.data);
};

// Reservations endpoints (deprecated - usar bookings.js en su lugar)
export const getUserReservations = () => {
  const url = isFullUrl(p) ? "/reservations" : `${p}/reservations`;
  return courtsApi.get(url).then((r) => r.data);
};

export const getAllReservations = () => {
  const url = isFullUrl(p) ? "/reservations/all" : `${p}/reservations/all`;
  return courtsApi.get(url).then((r) => r.data);
};

export const updateReservation = (id, payload) => {
  const url = isFullUrl(p) ? `/reservations/${id}` : `${p}/reservations/${id}`;
  return courtsApi.put(url, payload).then((r) => r.data);
};

export const deleteReservation = (id) => {
  const url = isFullUrl(p) ? `/reservations/${id}` : `${p}/reservations/${id}`;
  return courtsApi.delete(url).then((r) => r.data);
};
