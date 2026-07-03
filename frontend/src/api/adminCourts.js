import axios from "axios";

const p = import.meta.env.VITE_COURTS_ADMIN_PREFIX || "http://localhost:3002/api/courts";
const searchPrefix =
  import.meta.env.VITE_COURTS_PREFIX || "http://localhost:3003/api/search/courts";

const courtsAdminApi = axios.create({
  baseURL: p,
  headers: {
    "Content-Type": "application/json",
    Accept: "application/json",
  },
});

courtsAdminApi.interceptors.request.use((config) => {
  const token = localStorage.getItem("jwt");
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export const getAllCourts = () =>
  courtsAdminApi.get("", { params: { _t: Date.now() } }).then((r) => r.data);

export const createCourt = (payload) => courtsAdminApi.post("", payload).then((r) => r.data);

export const updateCourt = (id, payload) =>
  courtsAdminApi.put(`/${id}`, payload).then((r) => r.data);

export const deleteCourt = (id) => courtsAdminApi.delete(`/${id}`).then((r) => r.data);

export const syncCourtSearchIndex = (id) =>
  axios.post(`${searchPrefix}/${id}/action/sync`).then((r) => r.data);
