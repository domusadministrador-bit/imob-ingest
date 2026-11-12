// Formatação para a tela. Os valores e as regras vêm prontos da API; aqui só se formata.

const money = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });

export const formatMoney = (cents: number) => money.format(cents / 100);

// Desconto em centésimos de ponto percentual: 6039 vira "60,39%".
export const formatPercent = (bp: number) =>
  (bp / 100).toLocaleString("pt-BR", { minimumFractionDigits: 0, maximumFractionDigits: 2 }) + "%";

export const formatArea = (m2: number) =>
  m2.toLocaleString("pt-BR", { maximumFractionDigits: 2 }) + " m²";

// Data sem hora (AAAA-MM-DD), formatada sem fuso.
export function formatDate(iso: string): string {
  const [y, m, d] = iso.split("-");
  return `${d}/${m}/${y}`;
}

export const typeLabels: Record<string, string> = {
  apartment: "Apartamento",
  house: "Casa",
  land: "Terreno",
  commercial: "Comercial",
  other: "Outro",
};

export const modeLabels: Record<string, string> = {
  direct_online: "Venda Direta Online",
  online: "Venda Online",
  sfi_auction: "Leilão SFI",
  open_bid: "Licitação Aberta",
  other: "Outra modalidade",
};

// Precisão do local, por extenso (docs/05-ficha.md, seção 6.3: "junto do local, a precisão").
export const precisionLabels: Record<string, string> = {
  number: "Local no número",
  number_approx: "Local no número, aproximado",
  street: "Local na rua",
  district: "Local no bairro",
  city: "Só a cidade é conhecida",
};

// Valor em reais por extenso curto, para botões: 200000 vira "R$ 200 mil".
export function formatShortReais(v: number): string {
  if (v >= 1_000_000) return `R$ ${(v / 1_000_000).toLocaleString("pt-BR", { maximumFractionDigits: 1 })} mi`;
  if (v >= 1_000) return `R$ ${Math.round(v / 1_000)} mil`;
  return `R$ ${v}`;
}

// Primeiro item da lista e quantos mais: "Casa +1".
export function summarizeList(values: string[], labels: Record<string, string>): string {
  if (values.length === 0) return "";
  const first = labels[values[0]] ?? values[0];
  return values.length > 1 ? `${first} +${values.length - 1}` : first;
}
