import { BedDouble, Car, CircleDashed, ExternalLink, MapPin, Ruler } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import { SaveButton } from "../saved/SaveButton";
import type { Listing } from "../../api/client";
import { formatArea, formatMoney, formatPercent, modeLabels, precisionLabels, typeLabels } from "./format";

type Props = {
  listing: Listing;
  selected: boolean;
  onSelect: (id: string) => void;
  saved?: boolean;
  savePending?: boolean;
  onToggleSave?: () => void;
};

// Card de um imóvel. Componente de apresentação: recebe tudo por propriedade.
export function ListingCard({ listing: l, selected, onSelect, saved = false, savePending, onToggleSave }: Props) {
  return (
    <article
      id={`imovel-${l.id}`}
      onClick={() => onSelect(l.id)}
      className={cn(
        "cursor-pointer rounded-xl border bg-card p-4 text-card-foreground transition-[box-shadow,border-color] hover:border-foreground/20 hover:shadow-md",
        selected && "border-primary ring-2 ring-primary/30 hover:border-primary",
      )}
    >
      <div className="flex items-center justify-between gap-2">
        <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
          {typeLabels[l.property_type]} · {modeLabels[l.sale_mode]}
        </p>
        {onToggleSave && <SaveButton saved={saved} pending={savePending} onToggle={onToggleSave} className="-my-1.5 -mr-1.5" />}
      </div>

      <div className="mt-1 flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-xl font-semibold tracking-tight tabular-nums">{formatMoney(l.price_cents)}</p>
          {l.appraisal_cents > 0 && (
            <p className="text-sm text-muted-foreground tabular-nums">Avaliação {formatMoney(l.appraisal_cents)}</p>
          )}
        </div>
        {l.discount_bp > 0 && (
          <div className="shrink-0 rounded-lg bg-primary/10 px-2.5 py-1.5 text-right text-primary">
            <p className="text-base leading-tight font-semibold tabular-nums">{formatPercent(l.discount_bp)}</p>
            <p className="text-[11px] leading-tight">abaixo da avaliação</p>
          </div>
        )}
      </div>

      <p className="mt-3 flex items-start gap-1.5 text-sm">
        <MapPin className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
        <span>{l.district}, {l.city} – {l.uf}</span>
      </p>

      {(l.area_m2 || l.bedrooms || l.parking_spots) && (
        <p className="mt-1.5 flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
          {l.area_m2 ? <Fact icon={<Ruler />} text={formatArea(l.area_m2)} /> : null}
          {l.bedrooms ? <Fact icon={<BedDouble />} text={`${l.bedrooms} quarto${l.bedrooms > 1 ? "s" : ""}`} /> : null}
          {l.parking_spots ? <Fact icon={<Car />} text={`${l.parking_spots} vaga${l.parking_spots > 1 ? "s" : ""}`} /> : null}
        </p>
      )}

      <div className="mt-3 flex flex-wrap gap-1.5">
        {l.is_new && <Badge>Novo na lista</Badge>}
        {l.price_dropped && <Badge className="bg-amber-100 text-amber-900 dark:bg-amber-500/20 dark:text-amber-200">Preço caiu</Badge>}
        {!l.accepts_financing && <Badge variant="secondary">Só à vista, segundo a lista</Badge>}
        {l.location ? (
          !l.location.exact && (
            <Badge variant="outline" className="text-muted-foreground">
              <CircleDashed aria-hidden />
              {precisionLabels[l.location.precision]}
            </Badge>
          )
        ) : (
          <Badge variant="outline" className="text-muted-foreground">Ainda sem localização</Badge>
        )}
      </div>

      <div className="mt-3 flex items-center justify-between gap-2 border-t pt-3 text-xs text-muted-foreground">
        <span className="tabular-nums">Imóvel nº {l.caixa_id}</span>
        <a href={l.source_url} target="_blank" rel="noreferrer" onClick={(e) => e.stopPropagation()}
          className="inline-flex items-center gap-1 font-medium text-primary hover:underline">
          Ver na Caixa
          <ExternalLink className="size-3.5" aria-hidden />
        </a>
      </div>
    </article>
  );
}

function Fact({ icon, text }: { icon: React.ReactNode; text: string }) {
  return (
    <span className="inline-flex items-center gap-1.5 [&_svg]:size-4">
      {icon}
      {text}
    </span>
  );
}
