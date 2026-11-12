import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { formatDate } from "./format";
import type { Sort } from "./params";

type Props = {
  title: string;
  listDate?: string | null;
  sort: Sort;
  onSort: (sort: Sort) => void;
};

const SORTS: Record<Sort, string> = { recent: "Mais recentes", price: "Menor preço", discount: "Maior desconto" };

// Cabeçalho da lista: onde se busca, a data da lista e a ordem.
export function ListHeader({ title, listDate, sort, onSort }: Props) {
  return (
    <div className="sticky top-0 z-10 flex items-center justify-between gap-3 border-b bg-background/95 px-4 py-3 backdrop-blur">
      <div className="min-w-0">
        <h1 className="truncate text-base font-semibold">{title}</h1>
        <p className="text-xs text-muted-foreground">
          {listDate ? `Lista da Caixa de ${formatDate(listDate)}` : "Nenhuma lista carregada ainda"}
        </p>
      </div>
      <Select value={sort} onValueChange={(v) => onSort(v as Sort)}>
        <SelectTrigger size="sm" aria-label="Ordenar" className="w-36 shrink-0 sm:w-40">
          <SelectValue />
        </SelectTrigger>
        <SelectContent align="end">
          {Object.entries(SORTS).map(([value, label]) => (
            <SelectItem key={value} value={value}>{label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}
