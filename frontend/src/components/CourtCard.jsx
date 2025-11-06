import { Link } from "react-router-dom";

export default function CourtCard({ court }) {
  if (!court) return null;
  return (
    <article className="card">
      <div className="row" style={{ justifyContent: "space-between" }}>
        <h3>{court.name}</h3>
        <span className="badge">{court.sport}</span>
      </div>

      <p style={{ margin: "6px 0", color: "var(--muted)" }}>
        {court.city} • {court.surface || "—"} {court.indoor ? "• Indoor" : ""}{" "}
        {court.lights ? "• Luces" : ""}
      </p>

      <div
        className="row"
        style={{ justifyContent: "space-between", marginTop: 8 }}
      >
        <strong>${court.price_per_hour}/h</strong>
        <Link
          to={`/detail/${court.id}`}
          className="link-btn btn-outline btn-small"
        >
          Ver detalles
        </Link>
      </div>
    </article>
  );
}
