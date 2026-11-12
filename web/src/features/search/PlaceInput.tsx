import { useState } from "react";
import type { Place } from "../../api/client";

type Props = {
  value: string; // texto mostrado (nome do lugar escolhido ou o que se digita)
  onQueryChange: (q: string) => void;
  suggestions: Place[];
  onPick: (place: Place) => void;
  onClear: () => void;
};

// Campo de cidade e bairro. As sugestões vêm por propriedade (GET /places, no hook da página).
export function PlaceInput({ value, onQueryChange, suggestions, onPick, onClear }: Props) {
  const [open, setOpen] = useState(false);
  return (
    <div className="relative w-full sm:w-72">
      <label className="sr-only" htmlFor="busca-lugar">
        Cidade ou bairro
      </label>
      <input
        id="busca-lugar"
        type="search"
        value={value}
        placeholder="Cidade ou bairro"
        autoComplete="off"
        onChange={(e) => {
          onQueryChange(e.target.value);
          setOpen(true);
          if (e.target.value === "") onClear();
        }}
        onFocus={() => setOpen(true)}
        onBlur={() => setTimeout(() => setOpen(false), 150)}
        className="w-full rounded-full border border-slate-300 px-4 py-1.5 text-sm"
      />
      {open && suggestions.length > 0 && (
        <ul className="absolute z-20 mt-1 max-h-72 w-full overflow-auto rounded-lg border border-slate-200 bg-white shadow-lg">
          {suggestions.map((p) => (
            <li key={`${p.kind}-${p.uf}-${p.city}-${p.district ?? ""}`}>
              <button
                type="button"
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => {
                  onPick(p);
                  setOpen(false);
                }}
                className="flex w-full justify-between gap-2 px-3 py-2 text-left text-sm hover:bg-slate-100"
              >
                <span>
                  {p.label}
                  <span className="text-slate-500">
                    {p.kind === "district" ? `, ${p.city_label}` : ""} – {p.uf}
                  </span>
                </span>
                <span className="text-xs text-slate-500">{p.listings}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
