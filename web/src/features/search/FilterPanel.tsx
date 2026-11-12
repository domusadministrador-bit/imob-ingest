import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { DetailsSection, DiscountSection, ModeSection, PriceSection, TypeSection, type SectionProps } from "./FilterSections";
import { activeFilterCount, NO_FILTERS } from "./params";

type Props = SectionProps & {
  onClose?: () => void;
  footer?: React.ReactNode; // na gaveta do celular: botão "Ver imóveis"
};

// Todos os filtros num painel: coluna à direita do mapa nas telas largas, gaveta nas outras.
export function FilterPanel({ params: p, onChange, onClose, footer }: Props) {
  const count = activeFilterCount(p);
  return (
    <div className="flex h-full flex-col">
      <div className="flex items-center justify-between gap-2 border-b px-4 py-3">
        <h2 className="text-base font-semibold">
          Filtros{count > 0 && <span className="ml-1.5 text-sm font-normal text-muted-foreground">· {count}</span>}
        </h2>
        <div className="flex items-center gap-1">
          {count > 0 && <Button variant="ghost" size="sm" onClick={() => onChange(NO_FILTERS)}>Limpar</Button>}
          {onClose && (
            <Button variant="ghost" size="icon-sm" aria-label="Fechar filtros" onClick={onClose}>
              <X />
            </Button>
          )}
        </div>
      </div>
      <div className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto px-4 py-5">
        <TypeSection params={p} onChange={onChange} />
        <Separator />
        <PriceSection params={p} onChange={onChange} />
        <DiscountSection params={p} onChange={onChange} />
        <Separator />
        <ModeSection params={p} onChange={onChange} />
        <Separator />
        <DetailsSection params={p} onChange={onChange} />
      </div>
      {footer && <div className="border-t p-3">{footer}</div>}
    </div>
  );
}
