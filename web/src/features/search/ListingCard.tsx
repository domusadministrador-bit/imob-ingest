import type { Listing } from "../../api/client";
import { formatArea, formatMoney, formatPercent, modeLabels, precisionLabels, typeLabels } from "./format";

type Props = {
  listing: Listing;
  selected: boolean;
  onSelect: (id: string) => void;
};

// Card de um imóvel. Componente de apresentação: recebe tudo por propriedade.
export function ListingCard({ listing: l, selected, onSelect }: Props) {
  const details = [
    typeLabels[l.property_type],
    l.area_m2 ? formatArea(l.area_m2) : undefined,
    l.bedrooms ? `${l.bedrooms} quarto${l.bedrooms > 1 ? "s" : ""}` : undefined,
  ].filter(Boolean);

  return (
    <article
      id={`imovel-${l.id}`}
      onClick={() => onSelect(l.id)}
      className={`cursor-pointer rounded-lg border p-3 transition-colors ${
        selected ? "border-sky-600 bg-sky-50" : "border-slate-200 hover:border-slate-400"
      }`}
    >
      <div className="flex items-baseline justify-between gap-2">
        <p className="text-lg font-semibold">{formatMoney(l.price_cents)}</p>
        {l.discount_bp > 0 && (
          <p className="text-sm text-slate-600">{formatPercent(l.discount_bp)} abaixo da avaliação</p>
        )}
      </div>
      <p className="text-sm text-slate-700">{details.join(" · ")}</p>
      <p className="text-sm text-slate-700">
        {l.district}, {l.city} – {l.uf}
      </p>
      <div className="mt-2 flex flex-wrap items-center gap-1.5 text-xs">
        <span className="rounded bg-slate-100 px-1.5 py-0.5">{modeLabels[l.sale_mode]}</span>
        {!l.accepts_financing && <span className="rounded bg-slate-100 px-1.5 py-0.5">Só à vista, segundo a lista</span>}
        {l.is_new && <span className="rounded bg-emerald-100 px-1.5 py-0.5 text-emerald-800">Novo na lista</span>}
        {l.price_dropped && <span className="rounded bg-amber-100 px-1.5 py-0.5 text-amber-800">Preço caiu</span>}
        {l.location ? (
          !l.location.exact && <span className="text-slate-500">Local {precisionLabels[l.location.precision]}</span>
        ) : (
          <span className="text-slate-500">Ainda sem localização</span>
        )}
      </div>
      <a
        href={l.source_url}
        target="_blank"
        rel="noreferrer"
        onClick={(e) => e.stopPropagation()}
        className="mt-2 inline-block text-sm text-sky-700 underline"
      >
        Ver na Caixa
      </a>
    </article>
  );
}
