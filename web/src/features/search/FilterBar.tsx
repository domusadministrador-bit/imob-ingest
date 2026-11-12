import { useState, type ReactNode } from "react";
import { modeLabels, typeLabels } from "./format";
import { inList, toggleInList, type SearchParams, type Sort } from "./params";

type Props = {
  params: SearchParams;
  onChange: (patch: Partial<SearchParams>) => void;
  placeInput: ReactNode;
};

const chip = (on: boolean) =>
  `rounded-full border px-3 py-1 text-sm ${on ? "border-sky-600 bg-sky-600 text-white" : "border-slate-300 hover:border-slate-500"}`;

// Filtros em chips (PRD, seção 7.1). Tudo vai para a URL por onChange.
export function FilterBar({ params: p, onChange, placeInput }: Props) {
  // No celular, os filtros ficam recolhidos para a lista aparecer logo.
  const [open, setOpen] = useState(false);
  const active = [p.type, p.mode, p.maxPrice, p.minDiscount, p.beds, p.minArea, p.fin].filter((v) => v !== undefined).length;
  const number = (key: keyof SearchParams) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
    onChange({ [key]: e.target.value === "" ? undefined : Number(e.target.value) });

  return (
    <div className="flex flex-col gap-2 border-b border-slate-200 p-3">
      <div className="flex flex-wrap items-center gap-2">
        {placeInput}
        <select
          aria-label="Ordenar"
          value={p.sort ?? "recent"}
          onChange={(e) => onChange({ sort: e.target.value === "recent" ? undefined : (e.target.value as Sort) })}
          className="rounded-full border border-slate-300 px-3 py-1.5 text-sm"
        >
          <option value="recent">Mais recentes</option>
          <option value="price">Menor preço</option>
          <option value="discount">Maior desconto</option>
        </select>
        <button type="button" className={`${chip(active > 0)} md:hidden`} aria-expanded={open} onClick={() => setOpen(!open)}>
          {active > 0 ? `Filtros (${active})` : "Filtros"}
        </button>
      </div>

      <div className={`${open ? "flex" : "hidden"} flex-col gap-2 md:flex`}>
        <div className="flex flex-wrap items-center gap-1.5" role="group" aria-label="Tipo de imóvel">
          {Object.entries(typeLabels).map(([value, label]) => (
            <button key={value} type="button" className={chip(inList(p.type, value))} aria-pressed={inList(p.type, value)}
              onClick={() => onChange({ type: toggleInList(p.type, value) })}>
              {label}
            </button>
          ))}
        </div>

        <div className="flex flex-wrap items-center gap-1.5" role="group" aria-label="Modalidade">
          {Object.entries(modeLabels).map(([value, label]) => (
            <button key={value} type="button" className={chip(inList(p.mode, value))} aria-pressed={inList(p.mode, value)}
              onClick={() => onChange({ mode: toggleInList(p.mode, value) })}>
              {label}
            </button>
          ))}
        </div>

        <div className="flex flex-wrap items-center gap-2 text-sm">
          <label className="flex items-center gap-1">
            Preço até R$
            <input type="number" min={0} step={10000} value={p.maxPrice ?? ""} onChange={number("maxPrice")}
              className="w-28 rounded border border-slate-300 px-2 py-1" />
          </label>
          <label className="flex items-center gap-1">
            Desconto a partir de
            <select value={p.minDiscount ?? ""} onChange={number("minDiscount")} className="rounded border border-slate-300 px-2 py-1">
              <option value="">qualquer</option>
              {[20, 30, 40, 50, 60, 70].map((d) => (
                <option key={d} value={d}>{d}%</option>
              ))}
            </select>
          </label>
          <label className="flex items-center gap-1">
            Quartos
            <select value={p.beds ?? ""} onChange={number("beds")} className="rounded border border-slate-300 px-2 py-1">
              <option value="">qualquer</option>
              {[1, 2, 3, 4].map((b) => (
                <option key={b} value={b}>{b}+</option>
              ))}
            </select>
          </label>
          <label className="flex items-center gap-1">
            Área a partir de
            <input type="number" min={0} step={10} value={p.minArea ?? ""} onChange={number("minArea")}
              className="w-20 rounded border border-slate-300 px-2 py-1" />
            m²
          </label>
          <button type="button" className={chip(p.fin === "sim")} aria-pressed={p.fin === "sim"}
            onClick={() => onChange({ fin: p.fin === "sim" ? undefined : "sim" })}>
            Aceita financiamento
          </button>
        </div>
      </div>
    </div>
  );
}
