//búsqueda + listado
import { useEffect, useState } from "react";
import { searchCourts } from "@/api/search";
import CourtCard from "@/components/CourtCard.jsx";
import SearchBar from "@/components/SearchBar.jsx";
import { Link } from "react-router-dom";
import { useAuth } from "@/store/auth.jsx";
import { useNavigate } from "react-router-dom";

export default function Home() {
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [data, setData] = useState({ items: [], total: 0 });
  const [loading, setLoading] = useState(false);
  const { jwt, setJwt } = useAuth();
  const nav = useNavigate();

  const fetchData = async (p = page, query = q) => {
    try {
      setLoading(true);
      // Empty query should still show paginated results
      const res = await searchCourts(query || "", {
        page: p,
        size: 10,
        sort: "price_asc",
      });
      setData(res);
    } catch {
      setData({ items: [], total: 0 });
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData(1, ""); /* carga inicial con empty query */
  }, []);

  const handleSearch = () => {
    setPage(1);
    fetchData(1, q);
  };

  const handleLogout = () => {
    setJwt(null);
    nav("/login");
  };

  return (
    <main className="container">
      <nav
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: 20,
        }}
      >
        <h1>Buscar Canchas</h1>
        <div style={{ display: "flex", gap: 12 }}>
          <Link to="/my-actions">Mis Reservas</Link>
          <Link to="/admin">Admin</Link>
          <button onClick={handleLogout}>Cerrar Sesión</button>
        </div>
      </nav>

      <SearchBar q={q} setQ={setQ} onSearch={handleSearch} />

      {loading && <p>Cargando...</p>}

      <section style={{ marginTop: 12 }}>
        {data.items.map((c) => (
          <CourtCard key={c.id} court={c} />
        ))}
        {!loading && data.items.length === 0 && <p>Sin resultados…</p>}
      </section>

      {data.total > 0 && (
        <div
          style={{
            display: "flex",
            gap: 8,
            marginTop: 12,
            justifyContent: "center",
            alignItems: "center",
          }}
        >
          <button
            disabled={page === 1}
            onClick={() => {
              const p = page - 1;
              setPage(p);
              fetchData(p, q);
            }}
          >
            Anterior
          </button>
          <span>
            {" "}
            Página {page} de {Math.ceil(data.total / 10)}{" "}
          </span>
          <button
            disabled={page * 10 >= data.total}
            onClick={() => {
              const p = page + 1;
              setPage(p);
              fetchData(p, q);
            }}
          >
            Siguiente
          </button>
        </div>
      )}
    </main>
  );
}
