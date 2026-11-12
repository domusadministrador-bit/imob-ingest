import { useEffect } from "react";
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
};

export function ListingList({ items, loading, error, hasMore, loadingMore, onLoadMore, selectedId, onSelect }: Props) {
  // Ao escolher um ponto no mapa, o card correspondente aparece na lista.
  useEffect(() => {
    if (selectedId) document.getElementById(`imovel-${selectedId}`)?.scrollIntoView({ block: "nearest", behavior: "smooth" });
  }, [selectedId]);

  if (error) return <p className="p-4 text-red-700">Não foi possível buscar os imóveis: {error}</p>;
  if (loading && items.length === 0) return <p className="p-4 text-slate-500">Buscando imóveis…</p>;
  if (items.length === 0) return <p className="p-4 text-slate-500">Nenhum imóvel com estes filtros.</p>;

  return (
    <div className="flex flex-col gap-2 p-3">
      {items.map((l) => (
        <ListingCard key={l.id} listing={l} selected={l.id === selectedId} onSelect={onSelect} />
      ))}
      {hasMore && (
        <button
          type="button"
          onClick={onLoadMore}
          disabled={loadingMore}
          className="rounded border border-slate-300 py-2 text-sm hover:bg-slate-50 disabled:opacity-50"
        >
          {loadingMore ? "Carregando…" : "Ver mais imóveis"}
        </button>
      )}
    </div>
  );
}
