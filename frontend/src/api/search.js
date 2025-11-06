import api, { MOCK_MODE } from "./http";
import { mockSearchCourts } from "./mockApi";

const p = import.meta.env.VITE_SEARCH_PREFIX || "/api/search";

export const searchCourts = (q, params) => {
  if (MOCK_MODE) {
    return mockSearchCourts(q, params);
  }
  return api.get(p, { params: { q, ...params } }).then((r) => r.data);
};
