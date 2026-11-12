import { createRootRoute, createRoute, createRouter, Outlet } from "@tanstack/react-router";
import { HealthPage } from "./features/health/HealthPage";
import { validateSearch } from "./features/search/params";
import { SearchPage } from "./features/search/SearchPage";

// Rotas declaradas em código. Filtros e posição do mapa vivem na URL (validateSearch).
const rootRoute = createRootRoute({ component: Outlet });

const searchRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  validateSearch,
  component: SearchPage,
});

const statusRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/status",
  component: HealthPage,
});

export const router = createRouter({ routeTree: rootRoute.addChildren([searchRoute, statusRoute]) });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
