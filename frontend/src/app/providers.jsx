import { RouterProvider } from "react-router-dom";
import { router } from "./router";
import { AuthProvider } from "@/store/auth.jsx";
import Header from "@/components/Header.jsx";

export default function Providers() {
  return (
    <AuthProvider>
      <Header />
      <RouterProvider router={router} />
    </AuthProvider>
  );
}
