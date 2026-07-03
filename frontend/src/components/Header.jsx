import { useAuth } from "@/store/auth.jsx";
import { useEffect, useState } from "react";
import { me } from "@/api/users";

export default function Header() {
  const { jwt, setJwt } = useAuth();
  const [isAdmin, setIsAdmin] = useState(false);

  useEffect(() => {
    if (!jwt) {
      setIsAdmin(false);
      return;
    }
    me()
      .then((user) => setIsAdmin(user?.role === "admin"))
      .catch(() => setIsAdmin(false));
  }, [jwt]);

  return (
    <header className="container" style={{ paddingTop: 18, paddingBottom: 0 }}>
      <div
        className="card"
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          padding: "12px 16px",
        }}
      >
        <div className="row">
          <div className="badge">Reservas</div>
          <strong>CanchaYa</strong>
        </div>
        <nav className="row">
          <a href="/" style={{ color: "#cfd6ff", textDecoration: "none" }}>
            Buscar
          </a>
          <a
            href="/my-actions"
            style={{ color: "#cfd6ff", textDecoration: "none" }}
          >
            Mis reservas
          </a>
          {isAdmin && (
            <a href="/admin" style={{ color: "#cfd6ff", textDecoration: "none" }}>
              Admin
            </a>
          )}
          <button
            className="btn-ghost"
            onClick={() => {
              setJwt(null);
              location.href = "/login";
            }}
          >
            Salir
          </button>
        </nav>
      </div>
    </header>
  );
}
