// Cliente da API, tipado pelo contrato OpenAPI (schema.d.ts, gerado por `make openapi`).
// Componentes não chamam a API: quem chama são os hooks de cada feature.
import createClient from "openapi-fetch";
import type { components, paths } from "./schema";

export const api = createClient<paths>({ baseUrl: "" });

export type Health = components["schemas"]["HealthBody"];
export type Listing = components["schemas"]["Listing"];
export type ListingsPage = components["schemas"]["ListingsOutputBody"];
export type MapData = components["schemas"]["MapOutputBody"];
export type Place = components["schemas"]["Place"];
export type Me = components["schemas"]["Me"];
export type SavedListing = components["schemas"]["SavedListing"];
