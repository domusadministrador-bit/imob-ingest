import { MapPin, Search, X } from "lucide-react";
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
  const [active, setActive] = useState(0);
  const show = open && suggestions.length > 0;

  const pick = (p: Place) => {
    onPick(p);
    setOpen(false);
  };

  return (
    <div className="relative w-full">
      <label className="sr-only" htmlFor="busca-lugar">Cidade ou bairro</label>
      <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
      <input
        id="busca-lugar"
        type="text"
        role="combobox"
        aria-expanded={show}
        aria-controls="busca-lugar-opcoes"
        aria-autocomplete="list"
        value={value}
        placeholder="Cidade ou bairro"
        autoComplete="off"
        onChange={(e) => {
          onQueryChange(e.target.value);
          setOpen(true);
          setActive(0);
          if (e.target.value === "") onClear();
        }}
        onKeyDown={(e) => {
          if (!show) return;
          if (e.key === "ArrowDown") { e.preventDefault(); setActive((a) => Math.min(a + 1, suggestions.length - 1)); }
          if (e.key === "ArrowUp") { e.preventDefault(); setActive((a) => Math.max(a - 1, 0)); }
          if (e.key === "Enter") { e.preventDefault(); pick(suggestions[active]); }
          if (e.key === "Escape") setOpen(false);
        }}
        onFocus={() => setOpen(true)}
        onBlur={() => setTimeout(() => setOpen(false), 150)}
        className="h-10 w-full rounded-full border border-input bg-muted/40 pr-9 pl-9 text-sm outline-none transition-colors placeholder:text-muted-foreground focus-visible:border-ring focus-visible:bg-background focus-visible:ring-3 focus-visible:ring-ring/30"
      />
      {value && (
        <button type="button" aria-label="Limpar lugar"
          onClick={() => { onQueryChange(""); onClear(); }}
          className="absolute top-1/2 right-2 flex size-6 -translate-y-1/2 items-center justify-center rounded-full text-muted-foreground hover:bg-muted hover:text-foreground">
          <X className="size-4" />
        </button>
      )}
      {show && (
        <ul id="busca-lugar-opcoes" role="listbox"
          className="absolute z-30 mt-2 max-h-80 w-full overflow-auto rounded-xl border bg-popover p-1 text-popover-foreground shadow-lg">
          {suggestions.map((p, i) => (
            <li key={`${p.kind}-${p.uf}-${p.city}-${p.district ?? ""}`} role="option" aria-selected={i === active}>
              <button type="button"
                onMouseDown={(e) => e.preventDefault()}
                onMouseEnter={() => setActive(i)}
                onClick={() => pick(p)}
                className={`flex w-full items-center gap-3 rounded-lg px-3 py-2 text-left text-sm ${i === active ? "bg-muted" : ""}`}>
                <MapPin className="size-4 shrink-0 text-muted-foreground" aria-hidden />
                <span className="min-w-0 flex-1">
                  <span className="block truncate font-medium">{p.label}</span>
                  <span className="block truncate text-xs text-muted-foreground">
                    {p.kind === "district" ? `Bairro · ${p.city_label} – ${p.uf}` : `Cidade · ${p.uf}`}
                  </span>
                </span>
                <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                  {p.listings} {p.listings === 1 ? "imóvel" : "imóveis"}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
