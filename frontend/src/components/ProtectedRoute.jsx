import { Navigate } from "react-router-dom";
import { useAuth } from "@/store/auth.jsx";
import { useEffect, useState } from "react";
import { me } from "@/api/users";
import { MOCK_MODE } from "@/api/http";

export default function ProtectedRoute({ children, adminOnly = false }) {
  const { jwt } = useAuth();
  const [isAdmin, setIsAdmin] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!jwt) {
      setLoading(false);
      return;
    }
    if (adminOnly) {
      // En modo mock, verificar si el token contiene "admin"
      if (MOCK_MODE) {
        setIsAdmin(jwt.includes("admin"));
        setLoading(false);
        return;
      }
      me()
        .then((user) =>
          setIsAdmin(user?.role === "admin" || user?.is_admin === true)
        )
        .catch(() => setIsAdmin(false))
        .finally(() => setLoading(false));
    } else {
      setLoading(false);
    }
  }, [jwt, adminOnly]);

  if (loading) return <p>Cargando...</p>;
  if (!jwt) return <Navigate to="/login" replace />;
  if (adminOnly && !isAdmin) return <Navigate to="/" replace />;
  return children;
}
