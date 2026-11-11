import { createRootRoute, createRoute, createRouter, Outlet } from "@tanstack/react-router";
import { HealthPage } from "./features/health/HealthPage";

// Rotas declaradas em código. Filtros e posição do mapa vão viver na URL (validateSearch).
const rootRoute = createRootRoute({ component: Outlet });

const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: HealthPage,
});

export const router = createRouter({ routeTree: rootRoute.addChildren([indexRoute]) });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
