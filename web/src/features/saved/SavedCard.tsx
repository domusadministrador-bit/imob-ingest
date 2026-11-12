import { Link } from "@tanstack/react-router";
import { BedDouble, ExternalLink, MapPin, Ruler, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { SavedListing } from "../../api/client";
import { formatArea, formatDate, formatMoney, formatPercent, modeLabels, typeLabels } from "../search/format";

type Props = {
  item: SavedListing;
  removing: boolean;
  onRemove: () => void;
};

// Situação do imóvel na lista da Caixa, sempre descrita (nunca "vendido").
function ListingStatus({ item }: { item: SavedListing }) {
  if (item.listing_status === "removed") {
    return (
      <Badge variant="secondary" className="bg-muted text-foreground">
        Saiu da lista{item.removed_on ? ` em ${formatDate(item.removed_on)}` : ""}
      </Badge>
    );
  }
  if (item.listing_status === "missing") {
    return (
      <Badge className="bg-amber-100 text-amber-900 dark:bg-amber-500/20 dark:text-amber-200">
        Faltou na última lista{item.missing_since ? ` (${formatDate(item.missing_since)})` : ""}
      </Badge>
    );
  }
  return <Badge variant="outline" className="text-muted-foreground">Na lista atual</Badge>;
}

// Card de um imóvel salvo. Componente de apresentação.
export function SavedCard({ item: s, removing, onRemove }: Props) {
  const gone = s.listing_status === "removed";
  return (
    <article className="flex flex-col rounded-xl border bg-card p-4 text-card-foreground">
      <div className="flex items-start justify-between gap-2">
        <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
          {typeLabels[s.property_type]} · {modeLabels[s.sale_mode]}
        </p>
        <ListingStatus item={s} />
      </div>

      <div className={`mt-1.5 flex items-baseline justify-between gap-3 ${gone ? "opacity-60" : ""}`}>
        <p className="text-xl font-semibold tracking-tight tabular-nums">{formatMoney(s.price_cents)}</p>
        {s.discount_bp > 0 && (
          <p className="text-sm font-medium text-primary tabular-nums">{formatPercent(s.discount_bp)} abaixo da avaliação</p>
        )}
      </div>
      {gone && <p className="text-xs text-muted-foreground">Último preço publicado na lista.</p>}

      <p className="mt-3 flex items-start gap-1.5 text-sm">
        <MapPin className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
        <span>{s.district}, {s.city} – {s.uf}</span>
      </p>
      {(s.area_m2 || s.bedrooms) && (
        <p className="mt-1.5 flex gap-4 text-sm text-muted-foreground [&_svg]:size-4">
          {s.area_m2 ? <span className="inline-flex items-center gap-1.5"><Ruler />{formatArea(s.area_m2)}</span> : null}
          {s.bedrooms ? <span className="inline-flex items-center gap-1.5"><BedDouble />{s.bedrooms} quarto{s.bedrooms > 1 ? "s" : ""}</span> : null}
        </p>
      )}

      <div className="mt-auto flex flex-wrap items-center gap-2 border-t pt-3 text-sm [&]:mt-4">
        {s.location && (
          <Button asChild variant="outline" size="sm">
            <Link to="/" search={{ lat: s.location.lat, lng: s.location.lon, z: 15, sel: s.listing_id }}>
              <MapPin />Ver no mapa
            </Link>
          </Button>
        )}
        <Button asChild variant="ghost" size="sm">
          <a href={s.source_url} target="_blank" rel="noreferrer">Ver na Caixa<ExternalLink /></a>
        </Button>
        <Button variant="ghost" size="sm" className="ml-auto text-muted-foreground" disabled={removing} onClick={onRemove}>
          <Trash2 />Remover
        </Button>
      </div>
      <p className="mt-2 text-xs text-muted-foreground">
        Imóvel nº {s.caixa_id} · salvo em {new Date(s.saved_at).toLocaleDateString("pt-BR")}
      </p>
    </article>
  );
}
