import { ChevronDown, MapPinHouse, SlidersHorizontal } from "lucide-react";
import { useState, type ReactNode } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Separator } from "@/components/ui/separator";
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet";
import { cn } from "@/lib/utils";
import { DetailsSection, DiscountSection, ModeSection, PriceSection, TypeSection, type SectionProps } from "./FilterSections";
import { formatShortReais, typeLabels, summarizeList } from "./format";
import { activeFilterCount, NO_FILTERS } from "./params";

type Props = SectionProps & {
  placeInput: ReactNode;
};

// Barra do topo: marca, campo de lugar e filtros. No computador, cada filtro abre um
// menu; no celular, todos ficam numa gaveta.
export function SearchHeader({ params: p, onChange, placeInput }: Props) {
  const count = activeFilterCount(p);
  const more = [p.mode, p.beds, p.minArea, p.fin].filter((v) => v !== undefined).length;
  const types = (p.type ?? "").split(",").filter(Boolean);

  return (
    <header className="flex flex-col gap-3 border-b bg-background px-4 py-3 lg:flex-row lg:items-center lg:gap-4">
      <div className="flex items-center gap-3 lg:w-[480px] lg:shrink-0">
        <a href="/" className="flex shrink-0 items-center gap-1.5 text-lg font-semibold tracking-tight">
          <MapPinHouse className="size-5 text-primary" aria-hidden />
          Imob
        </a>
        <div className="min-w-0 flex-1 md:max-w-md lg:max-w-none">{placeInput}</div>
        <MobileFilters params={p} onChange={onChange} count={count} />
      </div>

      <div className="hidden flex-wrap items-center gap-2 md:flex">
        <FilterPill label={types.length ? summarizeList(types, typeLabels) : "Tipo"} active={types.length > 0}>
          <TypeSection params={p} onChange={onChange} />
        </FilterPill>
        <FilterPill label={p.maxPrice ? `Até ${formatShortReais(p.maxPrice)}` : "Preço"} active={!!p.maxPrice}>
          <PriceSection params={p} onChange={onChange} />
        </FilterPill>
        <FilterPill label={p.minDiscount ? `${p.minDiscount}% ou mais abaixo da avaliação` : "Desconto"} active={!!p.minDiscount}>
          <DiscountSection params={p} onChange={onChange} />
        </FilterPill>
        <FilterPill label={more ? `Mais filtros · ${more}` : "Mais filtros"} active={more > 0} wide>
          <div className="flex flex-col gap-5">
            <ModeSection params={p} onChange={onChange} />
            <Separator />
            <DetailsSection params={p} onChange={onChange} />
          </div>
        </FilterPill>
        {count > 0 && (
          <Button variant="ghost" size="sm" onClick={() => onChange(NO_FILTERS)}>Limpar filtros</Button>
        )}
      </div>
    </header>
  );
}

function FilterPill({ label, active, wide, children }: { label: string; active: boolean; wide?: boolean; children: ReactNode }) {
  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button variant="outline" size="sm"
          className={cn("rounded-full", active && "border-primary bg-primary/10 text-primary hover:bg-primary/15 hover:text-primary")}>
          {label}
          <ChevronDown className="opacity-60" />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="start" className={cn("p-4", wide ? "w-96" : "w-80")}>{children}</PopoverContent>
    </Popover>
  );
}

function MobileFilters({ params: p, onChange, count }: SectionProps & { count: number }) {
  const [open, setOpen] = useState(false);
  return (
    <div className="md:hidden">
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetTrigger asChild>
          <Button variant="outline" size="icon" className="relative size-10 rounded-full" aria-label={count ? `Filtros, ${count} ligados` : "Filtros"}>
            <SlidersHorizontal />
            {count > 0 && <Badge className="absolute -top-1 -right-1 h-5 min-w-5 rounded-full px-1.5">{count}</Badge>}
          </Button>
        </SheetTrigger>
        <SheetContent side="bottom" className="max-h-[85dvh] gap-0 rounded-t-2xl">
          <SheetHeader className="border-b">
            <SheetTitle>Filtros</SheetTitle>
            <SheetDescription className="sr-only">Escolha o que filtrar na busca</SheetDescription>
          </SheetHeader>
          <div className="flex flex-col gap-6 overflow-y-auto px-4 py-5">
            <TypeSection params={p} onChange={onChange} />
            <PriceSection params={p} onChange={onChange} />
            <DiscountSection params={p} onChange={onChange} />
            <ModeSection params={p} onChange={onChange} />
            <DetailsSection params={p} onChange={onChange} />
          </div>
          <SheetFooter className="flex-row border-t">
            <Button variant="ghost" className="flex-1" disabled={count === 0} onClick={() => onChange(NO_FILTERS)}>Limpar</Button>
            <Button className="flex-1" onClick={() => setOpen(false)}>Ver imóveis</Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
    </div>
  );
}
