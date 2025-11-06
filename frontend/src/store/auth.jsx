import { createContext, useContext, useState, useEffect } from "react";

const Ctx = createContext({ jwt: null, setJwt: () => {} });

export const AuthProvider = ({ children }) => {
  const [jwt, setJwt] = useState(localStorage.getItem("jwt"));
  useEffect(() => {
    if (jwt) localStorage.setItem("jwt", jwt);
    else localStorage.removeItem("jwt");
  }, [jwt]);

  return <Ctx.Provider value={{ jwt, setJwt }}>{children}</Ctx.Provider>;
};

export const useAuth = () => useContext(Ctx);
