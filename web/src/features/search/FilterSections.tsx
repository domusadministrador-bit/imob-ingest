import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { formatShortReais, modeLabels, typeLabels } from "./format";
import { inList, toggleInList, type SearchParams } from "./params";

// Campos de filtro. Os mesmos blocos aparecem nos menus do computador e na gaveta do
// celular. Componentes de apresentação: recebem os parâmetros e devolvem mudanças.
// Opção escolhida com a cor da marca, para não sumir no fundo.
const on = "data-[state=on]:border-primary data-[state=on]:bg-primary/10 data-[state=on]:text-primary";

export type SectionProps = {
  params: SearchParams;
  onChange: (patch: Partial<SearchParams>) => void;
};

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <fieldset className="flex flex-col gap-2.5">
      <legend className="mb-2.5 text-sm font-medium">{title}</legend>
      {children}
    </fieldset>
  );
}

function CheckList({ name, labels, value, onToggle, columns = 2 }: {
  name: string; labels: Record<string, string>; value?: string; onToggle: (v: string) => void; columns?: 1 | 2;
}) {
  return (
    <div className={`grid gap-x-4 gap-y-2.5 ${columns === 2 ? "grid-cols-2" : "grid-cols-1"}`}>
      {Object.entries(labels).map(([key, label]) => (
        <div key={key} className="flex items-center gap-2">
          <Checkbox id={`${name}-${key}`} checked={inList(value, key)} onCheckedChange={() => onToggle(key)} />
          <Label htmlFor={`${name}-${key}`} className="font-normal">{label}</Label>
        </div>
      ))}
    </div>
  );
}

export function TypeSection({ params: p, onChange }: SectionProps) {
  return (
    <Section title="Tipo de imóvel">
      <CheckList name="tipo" labels={typeLabels} value={p.type} onToggle={(v) => onChange({ type: toggleInList(p.type, v) })} />
    </Section>
  );
}

export function ModeSection({ params: p, onChange }: SectionProps) {
  return (
    <Section title="Modalidade de venda">
      <CheckList name="modalidade" columns={1} labels={modeLabels} value={p.mode} onToggle={(v) => onChange({ mode: toggleInList(p.mode, v) })} />
    </Section>
  );
}

const PRICES = [100_000, 200_000, 300_000, 500_000, 1_000_000];

export function PriceSection({ params: p, onChange }: SectionProps) {
  return (
    <Section title="Preço máximo">
      <div className="flex items-center gap-2">
        <span className="text-sm text-muted-foreground">R$</span>
        <Input
          type="number" inputMode="numeric" min={0} step={10000} placeholder="Sem limite" aria-label="Preço máximo em reais"
          value={p.maxPrice ?? ""}
          onChange={(e) => onChange({ maxPrice: e.target.value === "" ? undefined : Number(e.target.value) })}
        />
      </div>
      <ToggleGroup type="single" variant="outline" size="sm" spacing={1} className="flex-wrap"
        value={p.maxPrice ? String(p.maxPrice) : ""}
        onValueChange={(v) => onChange({ maxPrice: v ? Number(v) : undefined })}>
        {PRICES.map((v) => (
          <ToggleGroupItem key={v} value={String(v)} className={on}>até {formatShortReais(v)}</ToggleGroupItem>
        ))}
      </ToggleGroup>
    </Section>
  );
}

const DISCOUNTS = [20, 30, 40, 50, 60];

export function DiscountSection({ params: p, onChange }: SectionProps) {
  return (
    <Section title="Abaixo da avaliação, pelo menos">
      <ToggleGroup type="single" variant="outline" size="sm" spacing={1} className="flex-wrap"
        value={p.minDiscount ? String(p.minDiscount) : ""}
        onValueChange={(v) => onChange({ minDiscount: v ? Number(v) : undefined })}>
        {DISCOUNTS.map((d) => (
          <ToggleGroupItem key={d} value={String(d)} className={on}>{d}%</ToggleGroupItem>
        ))}
      </ToggleGroup>
    </Section>
  );
}

export function DetailsSection({ params: p, onChange }: SectionProps) {
  return (
    <>
      <Section title="Quartos">
        <ToggleGroup type="single" variant="outline" size="sm" spacing={1}
          value={p.beds ? String(p.beds) : ""} onValueChange={(v) => onChange({ beds: v ? Number(v) : undefined })}>
          {[1, 2, 3, 4].map((b) => (
            <ToggleGroupItem key={b} value={String(b)} className={`min-w-12 ${on}`}>{b}+</ToggleGroupItem>
          ))}
        </ToggleGroup>
      </Section>
      <Section title="Área mínima">
        <div className="flex items-center gap-2">
          <Input
            type="number" inputMode="numeric" min={0} step={10} placeholder="Qualquer" aria-label="Área mínima em metros quadrados"
            value={p.minArea ?? ""} className="max-w-36"
            onChange={(e) => onChange({ minArea: e.target.value === "" ? undefined : Number(e.target.value) })}
          />
          <span className="text-sm text-muted-foreground">m²</span>
        </div>
      </Section>
      <div className="flex items-center gap-2">
        <Checkbox id="financiamento" checked={p.fin === "sim"} onCheckedChange={(c) => onChange({ fin: c === true ? "sim" : undefined })} />
        <Label htmlFor="financiamento" className="font-normal">Aceita financiamento, segundo a lista</Label>
      </div>
    </>
  );
}
