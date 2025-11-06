import api, { MOCK_MODE } from "./http";
import { mockSearchCourts } from "./mockApi";

const p = import.meta.env.VITE_SEARCH_PREFIX || "/api/search";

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
  if (MOCK_MODE) {
    return mockSearchCourts(q, params);
  }
  return api.get(p, { params: buildParams(q, params) }).then((r) => r.data);
};
