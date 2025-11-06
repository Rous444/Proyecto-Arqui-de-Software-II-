import { createBrowserRouter } from "react-router-dom";
import Login from "@/pages/Login";
import Register from "@/pages/Register";
import Home from "@/pages/Home";
import Detail from "@/pages/Detail";
import Congrats from "@/pages/Congrats";
import MyActions from "@/pages/MyActions";
import Admin from "@/pages/AdminPanel";
import ProtectedRoute from "@/components/ProtectedRoute";

export const router = createBrowserRouter([
  { path: "/login", element: <Login /> },
  { path: "/register", element: <Register /> },
  {
    path: "/",
    element: (
      <ProtectedRoute>
        <Home />
      </ProtectedRoute>
    ),
  },
  {
    path: "/detail/:id",
    element: (
      <ProtectedRoute>
        <Detail />
      </ProtectedRoute>
    ),
  },
  {
    path: "/congrats",
    element: (
      <ProtectedRoute>
        <Congrats />
      </ProtectedRoute>
    ),
  },
  {
    path: "/my-actions",
    element: (
      <ProtectedRoute>
        <MyActions />
      </ProtectedRoute>
    ),
  },
  {
    path: "/admin",
    element: (
      <ProtectedRoute adminOnly>
        <Admin />
      </ProtectedRoute>
    ),
  },
]);
