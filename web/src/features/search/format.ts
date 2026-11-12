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

export const precisionLabels: Record<string, string> = {
  number: "no número",
  number_approx: "no número (aproximado)",
  street: "na rua",
  district: "no bairro",
  city: "só a cidade",
};
