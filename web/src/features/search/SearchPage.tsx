import { useNavigate, useSearch } from "@tanstack/react-router";
import { lazy, Suspense, useEffect, useState } from "react";
import { FilterBar } from "./FilterBar";
import { useListings, useMapPoints, usePlaces } from "./hooks";
import { ListingList } from "./ListingList";
import { BRAZIL, toApiFilters, type SearchParams } from "./params";
import { PlaceInput } from "./PlaceInput";
import { SourceFooter } from "./SourceFooter";

// O MapLibre é grande: o mapa carrega à parte, sem atrasar a lista.
const MapView = lazy(() => import("./MapView").then((m) => ({ default: m.MapView })));

function useDebounced<T>(value: T, ms: number): T {
  const [v, setV] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms);
    return () => clearTimeout(t);
  }, [value, ms]);
  return v;
}

// Página de busca: liga a URL, os dados e os componentes de apresentação.
export function SearchPage() {
  const params = useSearch({ from: "/" });
  const navigate = useNavigate({ from: "/" });
  const update = (patch: Partial<SearchParams>) =>
    navigate({ search: (prev: SearchParams) => clean({ ...prev, ...patch }), replace: true });

  const filters = toApiFilters(params);
  const listings = useListings(filters, params.sort ?? "recent", params.bbox);
  const points = useMapPoints(filters);

  const [placeText, setPlaceText] = useState(params.label ?? "");
  const places = usePlaces(useDebounced(placeText, 250));
  const placeChosen = placeText === params.label;

  const items = listings.data?.pages.flatMap((p) => p.items ?? []) ?? [];
  const listDate = listings.data?.pages[0]?.list_date ?? points.data?.list_date;
  const showMap = params.view === "map";

  return (
    <div className="flex h-dvh flex-col">
      <FilterBar
        params={params}
        onChange={update}
        placeInput={
          <PlaceInput
            value={placeText}
            onQueryChange={setPlaceText}
            suggestions={placeChosen ? [] : (places.data?.places ?? [])}
            onPick={(p) => {
              const label = p.kind === "district" ? `${p.label}, ${p.city_label} – ${p.uf}` : `${p.label} – ${p.uf}`;
              setPlaceText(label);
              update({ uf: p.uf, city: p.city, district: p.district || undefined, label, bbox: undefined, sel: undefined });
            }}
            onClear={() => update({ uf: undefined, city: undefined, district: undefined, label: undefined })}
          />
        }
      />
      <main className="grid min-h-0 flex-1 md:grid-cols-[minmax(340px,440px)_1fr]">
        <section className={`min-h-0 overflow-y-auto ${showMap ? "hidden md:block" : ""}`} aria-label="Lista de imóveis">
          <ListingList
            items={items}
            loading={listings.isPending}
            error={listings.error?.message}
            hasMore={listings.hasNextPage}
            loadingMore={listings.isFetchingNextPage}
            onLoadMore={() => listings.fetchNextPage()}
            selectedId={params.sel}
            onSelect={(id) => update({ sel: id })}
          />
        </section>
        <section className={`relative min-h-0 ${showMap ? "" : "hidden md:block"}`}>
          <Suspense fallback={<p className="p-4 text-slate-500">Carregando o mapa…</p>}>
          <MapView
            data={points.data}
            initial={{ lat: params.lat ?? BRAZIL.lat, lng: params.lng ?? BRAZIL.lng, z: params.z ?? BRAZIL.z }}
            selectedId={params.sel}
            areaActive={!!params.bbox}
            onMove={(pos) => update(pos)}
            onSelect={(id) => update({ sel: id })}
            onSearchArea={(bbox) => update({ bbox })}
            onClearArea={() => update({ bbox: undefined })}
          />
          </Suspense>
        </section>
      </main>
      <SourceFooter listDate={listDate} />
      <button
        type="button"
        onClick={() => update({ view: showMap ? undefined : "map" })}
        className="fixed bottom-16 right-4 rounded-full bg-sky-700 px-5 py-2.5 text-sm font-medium text-white shadow-lg md:hidden"
      >
        {showMap ? "Lista" : "Mapa"}
      </button>
    </div>
  );
}

const clean = (p: SearchParams): SearchParams =>
  Object.fromEntries(Object.entries(p).filter(([, v]) => v !== undefined && v !== "")) as SearchParams;
