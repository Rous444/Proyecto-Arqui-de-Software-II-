import { Link } from "react-router-dom";

export default function Congrats() {
  return (
    <main
      className="container"
      style={{ display: "grid", placeItems: "center", height: "70vh" }}
    >
      <div
        className="card"
        style={{ textAlign: "center", padding: "28px 24px", maxWidth: 480 }}
      >
        <div style={{ fontSize: 42, marginBottom: 10 }}>🎉</div>
        <h1>¡Reserva confirmada!</h1>
        <p style={{ color: "var(--muted)" }}>
          Tu reserva fue registrada y está pendiente de confirmación.
        </p>
        <div
          className="row"
          style={{ justifyContent: "center", marginTop: 12 }}
        >
          <Link to="/" className="link-btn btn-outline">
            Volver al inicio
          </Link>
          <Link to="/my-actions" className="link-btn btn-outline">
            Ver mis reservas
          </Link>
        </div>
      </div>
    </main>
  );
}
