//búsqueda + listado
import { useEffect, useState } from "react";
import { searchCourts } from "@/api/search";
import CourtCard from "@/components/CourtCard.jsx";
import { normalizeQuery, norm, expandQuery } from "@/utils/text";

const PAGE_SIZE = 9;

export default function Home() {
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [all, setAll] = useState([]); // 👈 lote cacheado
  const [filtered, setFiltered] = useState([]); // 👈 resultado de filtro local
  const [loading, setLoading] = useState(false);

  // 1) Cargar un lote amplio al iniciar (sin q)
  useEffect(() => {
    (async () => {
      setLoading(true);
      try {
        // si tu API no soporta size grande, subí la paginación o cambiá a 200
        const wide = await searchCourts(undefined, {
          page: 1,
          limit: 500,
          sort: "price_per_hour asc",
        });
        const courts = Array.isArray(wide?.courts) ? wide.courts : [];
        setAll(courts);
        setFiltered(courts);
      } finally {
        setLoading(false);
      }
    })();
  }, []);

  // 2) Filtro local (insensible a acentos y mayúsculas, con sinónimos)
  const applyLocalFilter = (raw) => {
    const nq = normalizeQuery(raw);
    if (!nq) return setFiltered(all);

    const variants = expandQuery(raw); // incluye nq + sinónimos
    const match = (txt) => {
      const t = norm(txt);
      return variants.some((v) => t.includes(v));
    };

    const result = all.filter((it) =>
      match(it.name) || match(it.sport_type || it.sport) || match(it.location || it.city)
    );

    setFiltered(result);
  };

  // 3) Buscar (solo local). Si querés, dejá un plan B al backend acá.
  const onSearch = () => {
    setPage(1);
    applyLocalFilter(q);
  };

  // 4) Datos paginados para render
  const start = (page - 1) * PAGE_SIZE;
  const current = filtered.slice(start, start + PAGE_SIZE);
  const total = filtered.length;

  return (
    <main className="container">
      <div className="card" style={{ marginBottom: 14 }}>
        <h1>Encontrá tu cancha</h1>
        <div className="row" style={{ marginTop: 8 }}>
          <input
            style={{ flex: 1 }}
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="cordoba, fútbol5, sintético..."
            onKeyDown={(e) => {
              if (e.key === "Enter") onSearch();
            }}
          />
          <button className="btn" onClick={onSearch}>
            Buscar
          </button>
        </div>
      </div>

      {loading && <div className="card">Cargando…</div>}

      <section className="grid">
        {current.map((c) => (
          <CourtCard key={c.id} court={c} />
        ))}
      </section>

      {!loading && current.length === 0 && (
        <div
          className="card"
          style={{ marginTop: 14, textAlign: "center", color: "var(--muted)" }}
        >
          Sin resultados… probá con otro filtro
        </div>
      )}

      {total > PAGE_SIZE && (
        <div
          className="row"
          style={{ justifyContent: "center", marginTop: 16 }}
        >
          <button
            className="btn-outline btn-small"
            disabled={page === 1}
            onClick={() => setPage((p) => Math.max(1, p - 1))}
          >
            Anterior
          </button>
          <span className="kbd">{page}</span>
          <button
            className="btn-outline btn-small"
            disabled={start + PAGE_SIZE >= total}
            onClick={() => setPage((p) => p + 1)}
          >
            Siguiente
          </button>
        </div>
      )}
    </main>
  );
}
