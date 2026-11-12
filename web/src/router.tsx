import { createRootRoute, createRoute, createRouter, Outlet } from "@tanstack/react-router";
import { LoginPage, validateLoginSearch } from "./features/account/LoginPage";
import { HealthPage } from "./features/health/HealthPage";
import { SavedPage } from "./features/saved/SavedPage";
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

const savedRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/salvos",
  component: SavedPage,
});

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/entrar",
  validateSearch: validateLoginSearch,
  component: LoginPage,
});

const statusRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/status",
  component: HealthPage,
});

export const router = createRouter({ routeTree: rootRoute.addChildren([searchRoute, savedRoute, loginRoute, statusRoute]) });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
