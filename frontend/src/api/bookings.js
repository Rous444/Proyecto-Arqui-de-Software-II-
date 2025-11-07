import api from "./http";
import axios from "axios";

const p = import.meta.env.VITE_BOOKINGS_PREFIX || "/api/bookings";

// Crear instancia de axios si el prefijo es una URL completa
const isFullUrl = (url) => url.startsWith("http://") || url.startsWith("https://");
const bookingsApi = isFullUrl(p)
  ? axios.create({
      baseURL: p,
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
    })
  : api;

// Interceptor para agregar token
bookingsApi.interceptors.request.use((config) => {
  const token = localStorage.getItem("jwt");
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export const createBooking = (payload) => {
  const url = isFullUrl(p) ? "" : p;
  return bookingsApi.post(url, payload).then((r) => r.data);
};

export const getBooking = (id) => {
  const url = isFullUrl(p) ? `/${id}` : `${p}/${id}`;
  return bookingsApi.get(url).then((r) => r.data);
};

export const getUserBookings = (userId) => {
  const url = isFullUrl(p) ? "" : p;
  const params = userId ? { params: { user_id: userId } } : {};
  return bookingsApi.get(url, params).then((r) => r.data);
};

export const getAllBookings = () => {
  const url = isFullUrl(p) ? "" : p;
  return bookingsApi.get(url).then((r) => r.data);
};

export const updateBooking = (id, payload) => {
  const url = isFullUrl(p) ? `/${id}` : `${p}/${id}`;
  return bookingsApi.put(url, payload).then((r) => r.data);
};

export const deleteBooking = (id) => {
  const url = isFullUrl(p) ? `/${id}` : `${p}/${id}`;
  return bookingsApi.delete(url).then((r) => r.data);
};

// Flujo aprobación admin
export const approveBooking = (id) => {
  const url = isFullUrl(p) ? `/${id}/action/admin` : `${p}/${id}/action/admin`;
  return bookingsApi.post(url, { action: "approve" }).then((r) => r.data);
};

export const rejectBooking = (id) => {
  const url = isFullUrl(p) ? `/${id}/action/admin` : `${p}/${id}/action/admin`;
  return bookingsApi.post(url, { action: "reject" }).then((r) => r.data);
};

export const requestChangeBooking = (id, payload) => {
  const url = isFullUrl(p) ? `/${id}/action/request-change` : `${p}/${id}/action/request-change`;
  return bookingsApi.post(url, payload).then((r) => r.data);
};

