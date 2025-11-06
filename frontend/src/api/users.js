import api, { MOCK_MODE } from "./http";
import { mockLogin, mockRegister, mockMe } from "./mockApi";

const p = import.meta.env.VITE_USERS_PREFIX || "/api/users";

export const login = (usernameOrEmail, password) => {
  if (MOCK_MODE) {
    return mockLogin(usernameOrEmail, password);
  }
  return api
    .post(`${p}/login`, { username_or_email: usernameOrEmail, password })
    .then((r) => r.data);
};

export const register = (userData) => {
  if (MOCK_MODE) {
    return mockRegister(userData);
  }
  return api.post(`${p}`, userData).then((r) => r.data);
};

export const me = () => {
  if (MOCK_MODE) {
    return mockMe();
  }
  return api.get(`${p}/me`).then((r) => r.data);
};
