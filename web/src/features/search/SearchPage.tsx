import { useNavigate, useSearch } from "@tanstack/react-router";
import { List, Map as MapIcon } from "lucide-react";
import { lazy, Suspense, useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useListings, useMapPoints, usePlaces } from "./hooks";
import { ListHeader } from "./ListHeader";
import { ListingList } from "./ListingList";
import { activeFilterCount, BRAZIL, NO_FILTERS, toApiFilters, type SearchParams } from "./params";
import { PlaceInput } from "./PlaceInput";
import { SearchHeader } from "./SearchHeader";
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
  const title = params.bbox ? "Área do mapa" : (params.label ?? "Todo o Brasil");

  return (
    <div className="flex h-dvh flex-col bg-background">
      <SearchHeader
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
      <main className="grid min-h-0 flex-1 md:grid-cols-[minmax(380px,460px)_1fr] xl:grid-cols-[520px_1fr]">
        <section className={`min-h-0 overflow-y-auto bg-muted/40 md:border-r ${showMap ? "hidden md:block" : ""}`} aria-label="Lista de imóveis">
          <ListHeader title={title} listDate={listDate} sort={params.sort ?? "recent"}
            onSort={(sort) => update({ sort: sort === "recent" ? undefined : sort })} />
          <ListingList
            items={items}
            loading={listings.isPending}
            error={listings.error?.message}
            hasMore={listings.hasNextPage}
            loadingMore={listings.isFetchingNextPage}
            onLoadMore={() => listings.fetchNextPage()}
            selectedId={params.sel}
            onSelect={(id) => update({ sel: id })}
            onClearFilters={activeFilterCount(params) > 0 ? () => update(NO_FILTERS) : undefined}
          />
          <SourceFooter listDate={listDate} />
        </section>
        <section className={`relative min-h-0 ${showMap ? "" : "hidden md:block"}`} aria-label="Mapa">
          <Suspense fallback={<Skeleton className="h-full w-full rounded-none" />}>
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
      <Button
        onClick={() => update({ view: showMap ? undefined : "map" })}
        className="fixed bottom-12 left-1/2 z-20 -translate-x-1/2 rounded-full px-5 shadow-lg md:hidden"
      >
        {showMap ? <List /> : <MapIcon />}
        {showMap ? "Lista" : "Mapa"}
      </Button>
    </div>
  );
}

const clean = (p: SearchParams): SearchParams =>
  Object.fromEntries(Object.entries(p).filter(([, v]) => v !== undefined && v !== "")) as SearchParams;
