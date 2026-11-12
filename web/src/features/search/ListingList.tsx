import { SearchX } from "lucide-react";
import { useEffect } from "react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import type { Listing } from "../../api/client";
import { ListingCard } from "./ListingCard";

type Props = {
  items: Listing[];
  loading: boolean;
  error?: string;
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => void;
  selectedId?: string;
  onSelect: (id: string) => void;
  onClearFilters?: () => void;
  savedIds?: Set<string>;
  savingId?: string;
  onToggleSave?: (id: string, saved: boolean) => void;
};

export function ListingList({
  items, loading, error, hasMore, loadingMore, onLoadMore, selectedId, onSelect, onClearFilters, savedIds, savingId, onToggleSave,
}: Props) {
  // Ao escolher um ponto no mapa, o card correspondente aparece na lista.
  useEffect(() => {
    if (selectedId) document.getElementById(`imovel-${selectedId}`)?.scrollIntoView({ block: "nearest", behavior: "smooth" });
  }, [selectedId]);

  if (error) {
    return (
      <p className="m-4 rounded-lg border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive">
        Não foi possível buscar os imóveis: {error}
      </p>
    );
  }
  if (loading && items.length === 0) {
    return (
      <div className="flex flex-col gap-3 p-4" aria-busy="true" aria-label="Buscando imóveis">
        {[0, 1, 2].map((i) => <Skeleton key={i} className="h-56 rounded-xl" />)}
      </div>
    );
  }
  if (items.length === 0) {
    return (
      <div className="flex flex-col items-center gap-3 px-6 py-16 text-center">
        <SearchX className="size-8 text-muted-foreground" aria-hidden />
        <p className="font-medium">Nenhum imóvel com estes filtros</p>
        <p className="text-sm text-muted-foreground">Tente outro lugar ou menos filtros.</p>
        {onClearFilters && <Button variant="outline" size="sm" onClick={onClearFilters}>Limpar filtros</Button>}
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-3 p-4">
      {items.map((l) => (
        <ListingCard key={l.id} listing={l} selected={l.id === selectedId} onSelect={onSelect}
          saved={savedIds?.has(l.id)} savePending={savingId === l.id}
          onToggleSave={onToggleSave ? () => onToggleSave(l.id, !!savedIds?.has(l.id)) : undefined} />
      ))}
      {hasMore && (
        <Button variant="outline" onClick={onLoadMore} disabled={loadingMore}>
          {loadingMore ? "Carregando…" : "Ver mais imóveis"}
        </Button>
      )}
    </div>
  );
}
