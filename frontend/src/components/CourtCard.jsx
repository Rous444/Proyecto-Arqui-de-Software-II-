import { Link } from "react-router-dom";

export default function CourtCard({ court }) {
  if (!court) return null;

  const sport = court.sport_type || court.sport || "—";
  const location = court.location || court.city || "—";

  return (
    <article className="card">
      <div className="row" style={{ justifyContent: "space-between" }}>
        <h3>{court.name}</h3>
        <span className="badge">{sport}</span>
      </div>

      <p style={{ margin: "6px 0", color: "var(--muted)" }}>{location}</p>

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
