import { formatDate } from "./format";

// Atribuição exigida em toda tela de busca (docs/04-dados-caixa.md, seção 7).
export function SourceFooter({ listDate }: { listDate?: string | null }) {
  return (
    <footer className="border-t border-slate-200 px-3 py-2 text-xs text-slate-600">
      <p>
        Fonte: Caixa Econômica Federal — venda-imoveis.caixa.gov.br.
        {listDate ? ` Lista de ${formatDate(listDate)}.` : " Nenhuma lista carregada ainda."}
      </p>
      <p>O Imob não tem vínculo com a Caixa. Confirme preço, disponibilidade e condições no anúncio oficial.</p>
    </footer>
  );
}
