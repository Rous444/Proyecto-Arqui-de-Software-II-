import axios from "axios";

// Habilitar modo mock si VITE_MOCK_MODE está configurado
const MOCK_MODE =
  import.meta.env.VITE_MOCK_MODE === "true" ||
  import.meta.env.VITE_MOCK_MODE === "1";

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE || "http://localhost:8000",
  withCredentials: false,
  headers: {
    "Content-Type": "application/json",
    Accept: "application/json",
  },
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem("jwt");
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  // Asegurar que siempre se envíe JSON
  if (config.data && typeof config.data === "object") {
    config.headers["Content-Type"] = "application/json";
  }

  // Marcar request como mock si está habilitado
  if (MOCK_MODE) {
    config._mockMode = true;
  }

  return config;
});

api.interceptors.response.use(
  (r) => r,
  (err) => {
    // En modo mock, no redirigir automáticamente
    if (!MOCK_MODE && err.response?.status === 401) {
      localStorage.removeItem("jwt");
      window.location.href = "/login";
    }
    return Promise.reject(err);
  }
);

// Exportar flag de mock mode
export { MOCK_MODE };

export default api;
