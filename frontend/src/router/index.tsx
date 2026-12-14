import { lazy } from "react";
import { createBrowserRouter, RouterProvider } from "react-router-dom";

import AuthPage from "@/pages/AuthPage";
import NotFoundPage from "@/pages/NotFoundPage";

import DashboardLayout from "@/layouts/DashboardLayout";
import RouteErrorPage from "@/pages/RouteErrorPage";

import ProtectedRoute from "@/components/auth/ProtectedRoute";

// Downloaded when first visited, so signing in does not load the whole app.
const DashboardPage = lazy(() => import("@/pages/DashboardPage"));
const NotesPage = lazy(() => import("@/pages/NotesPage"));
const DocumentsPage = lazy(() => import("@/pages/DocumentsPage"));

const router = createBrowserRouter([
    {
        path: "/auth",
        element: <AuthPage />,
    },
    {
        path: "/",
        element: <ProtectedRoute />,
        children: [
            {
                element: <DashboardLayout />,
                children: [
                    {
                        // Below the layout, so the menu stays usable.
                        errorElement: <RouteErrorPage />,
                        children: [
                            {
                                index: true,
                                element: <DashboardPage />,
                            },
                            {
                                path: "notes",
                                element: <NotesPage />,
                            },
                            {
                                path: "documents",
                                element: <DocumentsPage />,
                            },
                            {
                                path: "*",
                                element: <NotFoundPage />,
                            },
                        ],
                    },
                ],
            },
        ],
    },
]);

export default function AppRouter() {
    return <RouterProvider router={router} />;
}
