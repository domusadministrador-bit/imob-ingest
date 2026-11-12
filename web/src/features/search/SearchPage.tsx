import { useLocation, useNavigate, useSearch } from "@tanstack/react-router";
import { List, Map as MapIcon } from "lucide-react";
import { lazy, Suspense, useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetDescription, SheetTitle } from "@/components/ui/sheet";
import { Skeleton } from "@/components/ui/skeleton";
import { useMe } from "../account/hooks";
import { useSavedIds, useToggleSave } from "../saved/hooks";
import { AppBar } from "../shell/AppBar";
import { FilterPanel } from "./FilterPanel";
import { useListings, useMapPoints, usePlaces } from "./hooks";
import { ListHeader } from "./ListHeader";
import { ListingList } from "./ListingList";
import { activeFilterCount, BRAZIL, NO_FILTERS, toApiFilters, type SearchParams } from "./params";
import { PlaceInput } from "./PlaceInput";
import { SourceFooter } from "./SourceFooter";
import { useFilterPanel } from "./useFilterPanel";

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

// Página de busca: lista à esquerda, mapa no meio e filtros à direita (nas telas largas).
// Liga a URL, os dados e os componentes de apresentação.
export function SearchPage() {
  const params = useSearch({ from: "/" });
  const navigate = useNavigate({ from: "/" });
  const update = (patch: Partial<SearchParams>) =>
    navigate({ search: (prev: SearchParams) => clean({ ...prev, ...patch }), replace: true });

  const filters = toApiFilters(params);
  const listings = useListings(filters, params.sort ?? "recent", params.bbox);
  const points = useMapPoints(filters);
  const panel = useFilterPanel();

  // Salvar exige conta: sem login, o coração leva para "Entrar" e volta para cá.
  const me = useMe();
  const savedIds = useSavedIds(!!me.data);
  const toggleSave = useToggleSave();
  const here = useLocation({ select: (l) => l.href });
  const onToggleSave = (id: string, saved: boolean) => {
    if (!me.data) return navigate({ to: "/entrar", search: { volta: here } });
    toggleSave.mutate({ id, saved });
  };
  const savingId = toggleSave.isPending ? toggleSave.variables?.id : undefined;

  const [placeText, setPlaceText] = useState(params.label ?? "");
  const places = usePlaces(useDebounced(placeText, 250));
  const placeChosen = placeText === params.label;

  const items = listings.data?.pages.flatMap((p) => p.items ?? []) ?? [];
  const listDate = listings.data?.pages[0]?.list_date ?? points.data?.list_date;
  const showMap = params.view === "map";
  const filterCount = activeFilterCount(params);
  const title = params.bbox ? "Área do mapa" : (params.label ?? "Todo o Brasil");

  return (
    <div className="flex h-dvh flex-col bg-background">
      <AppBar
        center={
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
      <main className="flex min-h-0 flex-1">
        <section aria-label="Lista de imóveis"
          className={`min-h-0 w-full overflow-y-auto bg-muted/40 md:w-[400px] md:shrink-0 md:border-r xl:w-[420px] ${showMap ? "hidden md:block" : ""}`}>
          <ListHeader title={title} listDate={listDate} sort={params.sort ?? "recent"}
            onSort={(sort) => update({ sort: sort === "recent" ? undefined : sort })}
            filterCount={filterCount} filtersOpen={panel.open} onFilters={panel.toggle} />
          <ListingList
            items={items}
            loading={listings.isPending}
            error={listings.error?.message}
            hasMore={listings.hasNextPage}
            loadingMore={listings.isFetchingNextPage}
            onLoadMore={() => listings.fetchNextPage()}
            selectedId={params.sel}
            onSelect={(id) => update({ sel: id })}
            onClearFilters={filterCount > 0 ? () => update(NO_FILTERS) : undefined}
            savedIds={savedIds}
            savingId={savingId}
            onToggleSave={onToggleSave}
          />
          <SourceFooter listDate={listDate} />
        </section>

        <section aria-label="Mapa" className={`relative min-h-0 min-w-0 flex-1 ${showMap ? "" : "hidden md:block"}`}>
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
              savedIds={savedIds}
              onToggleSave={onToggleSave}
            />
          </Suspense>
        </section>

        {panel.docked && (
          <aside aria-label="Filtros" className="hidden w-80 shrink-0 border-l bg-background xl:block">
            <FilterPanel params={params} onChange={update} onClose={panel.toggle} />
          </aside>
        )}
      </main>

      <Sheet open={panel.sheetOpen} onOpenChange={panel.setSheetOpen}>
        <SheetContent side="right" showCloseButton={false} className="w-full gap-0 p-0 sm:max-w-sm">
          <SheetTitle className="sr-only">Filtros</SheetTitle>
          <SheetDescription className="sr-only">Escolha o que filtrar na busca</SheetDescription>
          <FilterPanel params={params} onChange={update} onClose={() => panel.setSheetOpen(false)}
            footer={<Button className="w-full" onClick={() => panel.setSheetOpen(false)}>Ver imóveis</Button>} />
        </SheetContent>
      </Sheet>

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
