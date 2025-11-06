import api, { MOCK_MODE } from "./http";
import {
  mockGetCourt,
  mockAvailability,
  mockReserve,
  mockGetUserReservations,
  mockGetAllReservations,
  mockUpdateReservation,
  mockDeleteReservation,
} from "./mockApi";

const p = import.meta.env.VITE_COURTS_PREFIX || "/api/courts";

export const getCourt = (id) => {
  if (MOCK_MODE) {
    return mockGetCourt(id);
  }
  return api.get(`${p}/${id}`).then((r) => r.data);
};

export const reserve = (payload) => {
  if (MOCK_MODE) {
    return mockReserve(payload);
  }
  return api.post(`${p}/reservations`, payload).then((r) => r.data);
};

export const availability = (id, body) => {
  if (MOCK_MODE) {
    return mockAvailability(id, body);
  }
  return api.post(`${p}/${id}/action/availability`, body).then((r) => r.data);
};

// Reservations endpoints
export const getUserReservations = () => {
  if (MOCK_MODE) {
    return mockGetUserReservations();
  }
  return api.get(`${p}/reservations`).then((r) => r.data);
};

export const getAllReservations = () => {
  if (MOCK_MODE) {
    return mockGetAllReservations();
  }
  return api.get(`${p}/reservations/all`).then((r) => r.data);
};

export const updateReservation = (id, payload) => {
  if (MOCK_MODE) {
    return mockUpdateReservation(id, payload);
  }
  return api.put(`${p}/reservations/${id}`, payload).then((r) => r.data);
};

export const deleteReservation = (id) => {
  if (MOCK_MODE) {
    return mockDeleteReservation(id);
  }
  return api.delete(`${p}/reservations/${id}`).then((r) => r.data);
};
