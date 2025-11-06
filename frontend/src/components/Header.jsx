import { useAuth } from "@/store/auth.jsx";

export default function Header() {
  const { setJwt } = useAuth();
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
          <a href="/admin" style={{ color: "#cfd6ff", textDecoration: "none" }}>
            Admin
          </a>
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
