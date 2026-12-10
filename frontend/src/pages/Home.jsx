// Búsqueda + listado: cada búsqueda y cada cambio de página consulta a
// search-api, que resuelve el texto, los filtros, el orden y la paginación en Solr.
import { useEffect, useState } from "react";
import { searchCourts } from "@/api/search";
import CourtCard from "@/components/CourtCard.jsx";

const PAGE_SIZE = 9;

const SPORTS = [
  { value: "", label: "Todos los deportes" },
  { value: "football", label: "Fútbol" },
  { value: "tennis", label: "Tenis" },
  { value: "padel", label: "Pádel" },
];

const SORTS = [
  { value: "", label: "Más relevantes" },
  { value: "price_per_hour asc", label: "Precio: menor a mayor" },
  { value: "price_per_hour desc", label: "Precio: mayor a menor" },
  { value: "name asc", label: "Nombre: A a Z" },
];

export default function Home() {
  const [q, setQ] = useState(""); // lo que se está escribiendo
  const [query, setQuery] = useState(""); // lo que se buscó al apretar Buscar
  const [sport, setSport] = useState("");
  const [sort, setSort] = useState("");
  const [page, setPage] = useState(1);
  const [result, setResult] = useState({ courts: [], total: 0, total_pages: 0 });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    (async () => {
      setLoading(true);
      setError("");
      try {
        const params = { page, limit: PAGE_SIZE };
        if (sport) params.sport_type = sport;
        if (sort) params.sort = sort;
        const data = await searchCourts(query, params);
        if (!cancelled) {
          setResult({
            courts: Array.isArray(data?.courts) ? data.courts : [],
            total: data?.total || 0,
            total_pages: data?.total_pages || 0,
          });
        }
      } catch (err) {
        if (!cancelled) {
          setResult({ courts: [], total: 0, total_pages: 0 });
          setError(err?.response?.data?.error || "No se pudo realizar la búsqueda");
        }
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [query, sport, sort, page]);

  const onSearch = () => {
    setPage(1);
    setQuery(q.trim());
  };

  const { courts, total, total_pages: totalPages } = result;

  return (
    <main className="container">
      <div className="card" style={{ marginBottom: 14 }}>
        <h1>Encontrá tu cancha</h1>
        <div className="row" style={{ marginTop: 8 }}>
          <input
            style={{ flex: 1 }}
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="cordoba, fútbol 5, sintético..."
            onKeyDown={(e) => {
              if (e.key === "Enter") onSearch();
            }}
          />
          <button className="btn" onClick={onSearch}>
            Buscar
          </button>
        </div>
        <div className="row" style={{ marginTop: 8, gap: 8, flexWrap: "wrap" }}>
          <select
            value={sport}
            onChange={(e) => {
              setSport(e.target.value);
              setPage(1);
            }}
          >
            {SPORTS.map((s) => (
              <option key={s.value} value={s.value}>
                {s.label}
              </option>
            ))}
          </select>
          <select
            value={sort}
            onChange={(e) => {
              setSort(e.target.value);
              setPage(1);
            }}
          >
            {SORTS.map((s) => (
              <option key={s.value} value={s.value}>
                {s.label}
              </option>
            ))}
          </select>
          {!loading && !error && (
            <span style={{ color: "var(--muted)", alignSelf: "center" }}>
              {total} {total === 1 ? "cancha" : "canchas"}
            </span>
          )}
        </div>
      </div>

      {loading && <div className="card">Cargando…</div>}

      {error && (
        <div className="card" style={{ marginBottom: 14, color: "var(--danger, #c0392b)" }}>
          {error}
        </div>
      )}

      <section className="grid">
        {courts.map((c) => (
          <CourtCard key={c.id} court={c} />
        ))}
      </section>

      {!loading && !error && courts.length === 0 && (
        <div
          className="card"
          style={{ marginTop: 14, textAlign: "center", color: "var(--muted)" }}
        >
          Sin resultados… probá con otro filtro
        </div>
      )}

      {totalPages > 1 && (
        <div className="row" style={{ justifyContent: "center", marginTop: 16 }}>
          <button
            className="btn-outline btn-small"
            disabled={page === 1 || loading}
            onClick={() => setPage((p) => Math.max(1, p - 1))}
          >
            Anterior
          </button>
          <span className="kbd">
            {page} / {totalPages}
          </span>
          <button
            className="btn-outline btn-small"
            disabled={page >= totalPages || loading}
            onClick={() => setPage((p) => p + 1)}
          >
            Siguiente
          </button>
        </div>
      )}
    </main>
  );
}
