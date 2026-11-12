import { SlidersHorizontal } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { formatDate } from "./format";
import type { Sort } from "./params";

type Props = {
  title: string;
  listDate?: string | null;
  sort: Sort;
  onSort: (sort: Sort) => void;
  filterCount: number;
  filtersOpen: boolean;
  onFilters: () => void;
};

const SORTS: Record<Sort, string> = { recent: "Mais recentes", price: "Menor preço", discount: "Maior desconto" };

// Cabeçalho da lista: onde se busca, a data da lista, a ordem e o botão dos filtros.
export function ListHeader({ title, listDate, sort, onSort, filterCount, filtersOpen, onFilters }: Props) {
  return (
    <div className="sticky top-0 z-10 flex flex-col gap-2.5 border-b bg-background/95 px-4 py-3 backdrop-blur">
      <div className="min-w-0">
        <h1 className="truncate text-base font-semibold">{title}</h1>
        <p className="text-xs text-muted-foreground">
          {listDate ? `Lista da Caixa de ${formatDate(listDate)}` : "Nenhuma lista carregada ainda"}
        </p>
      </div>
      <div className="flex items-center gap-2">
        <Button variant="outline" size="sm" aria-expanded={filtersOpen} onClick={onFilters}
          className={filterCount > 0 ? "border-primary text-primary hover:text-primary" : undefined}>
          <SlidersHorizontal />
          Filtros
          {filterCount > 0 && <Badge className="h-5 min-w-5 rounded-full px-1.5">{filterCount}</Badge>}
        </Button>
        <Select value={sort} onValueChange={(v) => onSort(v as Sort)}>
          <SelectTrigger size="sm" aria-label="Ordenar" className="ml-auto w-40">
            <SelectValue />
          </SelectTrigger>
          <SelectContent align="end">
            {Object.entries(SORTS).map(([value, label]) => (
              <SelectItem key={value} value={value}>{label}</SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    </div>
  );
}
