// Estado da busca na URL: filtros, posição do mapa e imóvel selecionado. Copiar a URL e
// abrir em outra aba reproduz a mesma tela (critério da Etapa 2).

export type Sort = "recent" | "price" | "discount";

export type SearchParams = {
  uf?: string;
  city?: string; // como vem na lista (GET /places)
  district?: string;
  label?: string; // nome da cidade ou bairro escolhido, para o campo de busca
  type?: string; // tipos separados por vírgula
  mode?: string; // modalidades separadas por vírgula
  minPrice?: number; // em reais
  maxPrice?: number;
  minDiscount?: number; // em %
  fin?: "sim" | "nao";
  minArea?: number; // em m²
  beds?: number;
  sort?: Sort;
  bbox?: string; // "minLon,minLat,maxLon,maxLat": a busca fica restrita à área do mapa
  lat?: number;
  lng?: number;
  z?: number;
  sel?: string; // imóvel selecionado
  view?: "map"; // no celular: mapa em tela cheia
};

export const BRAZIL = { lat: -14.2, lng: -51.9, z: 3.5 };

const text = (v: unknown) => (typeof v === "string" && v.trim() !== "" ? v.trim() : undefined);

const num = (v: unknown) => {
  const n = typeof v === "number" ? v : typeof v === "string" && v.trim() !== "" ? Number(v) : NaN;
  return Number.isFinite(n) && n > 0 ? n : undefined;
};

const coord = (v: unknown) => {
  const n = typeof v === "number" ? v : typeof v === "string" ? Number(v) : NaN;
  return Number.isFinite(n) ? n : undefined;
};

// validateSearch: o que vier estranho na URL é ignorado, não quebra a tela.
export function validateSearch(raw: Record<string, unknown>): SearchParams {
  const sort = raw.sort === "price" || raw.sort === "discount" ? raw.sort : undefined;
  const fin = raw.fin === "sim" || raw.fin === "nao" ? raw.fin : undefined;
  const p: SearchParams = {
    uf: text(raw.uf)?.toUpperCase(),
    city: text(raw.city),
    district: text(raw.district),
    label: text(raw.label),
    type: text(raw.type),
    mode: text(raw.mode),
    minPrice: num(raw.minPrice),
    maxPrice: num(raw.maxPrice),
    minDiscount: num(raw.minDiscount),
    fin,
    minArea: num(raw.minArea),
    beds: num(raw.beds),
    sort,
    bbox: text(raw.bbox),
    lat: coord(raw.lat),
    lng: coord(raw.lng),
    z: coord(raw.z),
    sel: text(raw.sel),
    view: raw.view === "map" ? "map" : undefined,
  };
  return Object.fromEntries(Object.entries(p).filter(([, v]) => v !== undefined)) as SearchParams;
}

// Filtros da API (GET /listings e GET /listings/map). Dinheiro vai em centavos.
export type ApiFilters = {
  uf?: string;
  city?: string;
  district?: string;
  type?: string;
  mode?: string;
  min_price?: number;
  max_price?: number;
  min_discount?: number;
  financing?: "true" | "false";
  min_area?: number;
  bedrooms?: number;
};

export function toApiFilters(p: SearchParams): ApiFilters {
  const f: ApiFilters = {
    uf: p.uf,
    city: p.city,
    district: p.district,
    type: p.type,
    mode: p.mode,
    min_price: p.minPrice ? Math.round(p.minPrice * 100) : undefined,
    max_price: p.maxPrice ? Math.round(p.maxPrice * 100) : undefined,
    min_discount: p.minDiscount,
    financing: p.fin === "sim" ? "true" : p.fin === "nao" ? "false" : undefined,
    min_area: p.minArea,
    bedrooms: p.beds,
  };
  return Object.fromEntries(Object.entries(f).filter(([, v]) => v !== undefined)) as ApiFilters;
}

// Lista de valores separados por vírgula: liga ou desliga um valor.
export function toggleInList(list: string | undefined, value: string): string | undefined {
  const items = new Set((list ?? "").split(",").filter(Boolean));
  if (items.has(value)) items.delete(value);
  else items.add(value);
  return items.size ? [...items].join(",") : undefined;
}

export function inList(list: string | undefined, value: string): boolean {
  return (list ?? "").split(",").includes(value);
}

// Quantos filtros estão ligados, fora o lugar e a ordem (para o botão "Filtros").
export function activeFilterCount(p: SearchParams): number {
  return [p.type, p.mode, p.maxPrice, p.minDiscount, p.beds, p.minArea, p.fin].filter((v) => v !== undefined).length;
}

// Remove todos os filtros, mantendo lugar, ordem e mapa.
export const NO_FILTERS: Partial<SearchParams> = {
  type: undefined, mode: undefined, minPrice: undefined, maxPrice: undefined, minDiscount: undefined,
  fin: undefined, minArea: undefined, beds: undefined,
};
