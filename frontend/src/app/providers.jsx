import { RouterProvider } from "react-router-dom";
import { router } from "./router";
import { AuthProvider } from "@/store/auth.jsx";

export default function Providers() {
  return (
    <AuthProvider>
      <RouterProvider router={router} />
    </AuthProvider>
  );
}
