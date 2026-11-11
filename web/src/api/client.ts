// Cliente da API, tipado pelo contrato OpenAPI (schema.d.ts, gerado por `make openapi`).
// Componentes não chamam a API: quem chama são os hooks de cada feature.
import createClient from "openapi-fetch";
import type { components, paths } from "./schema";

export const api = createClient<paths>({ baseUrl: "" });

export type Health = components["schemas"]["HealthBody"];
