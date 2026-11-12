import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import type { Listing } from "../../api/client";
import { ListingCard } from "./ListingCard";

const base: Listing = {
  id: "id-1",
  caixa_id: "8444413568670",
  uf: "RJ",
  city: "Araruama",
  district: "Itatiquara",
  price_cents: 6496297,
  appraisal_cents: 16400000,
  discount_bp: 6039,
  accepts_financing: false,
  property_type: "house",
  sale_mode: "direct_online",
  area_m2: 52.01,
  bedrooms: 2,
  first_seen_on: "2026-11-06",
  is_new: true,
  price_dropped: true,
  location: { lat: -22.8, lon: -42.3, precision: "district", radius_m: 1500, exact: false },
  source_url: "https://venda-imoveis.caixa.gov.br/sistema/detalhe-imovel.asp?hdnimovel=8444413568670",
};

const render = (l: Listing) => renderToStaticMarkup(<ListingCard listing={l} selected={false} onSelect={() => {}} />);

describe("ListingCard", () => {
  it("mostra preço, desconto, detalhes, selos e o link oficial", () => {
    const html = render(base).replace(/\s/g, " ");
    for (const text of ["R$ 64.962,97", "Avaliação R$ 164.000,00", "60,39%", "abaixo da avaliação", "Casa · Venda Direta Online",
      "Itatiquara, Araruama – RJ", "52,01 m²", "2 quartos", "Só à vista, segundo a lista", "Novo na lista", "Preço caiu",
      "Local no bairro", "Imóvel nº 8444413568670", "Ver na Caixa"]) {
      expect(html).toContain(text);
    }
    expect(html).toContain('href="https://venda-imoveis.caixa.gov.br/sistema/detalhe-imovel.asp?hdnimovel=8444413568670"');
  });

  it("não marca local quando é exato e avisa quando ainda não há localização", () => {
    expect(render({ ...base, location: { ...base.location!, precision: "number", exact: true } })).not.toContain("Local ");
    expect(render({ ...base, location: undefined })).toContain("Ainda sem localização");
  });

  it("mostra o coração só quando dá para salvar, com o estado certo", () => {
    expect(render(base)).not.toContain("Salvar imóvel");
    const card = (saved: boolean) =>
      renderToStaticMarkup(<ListingCard listing={base} selected={false} onSelect={() => {}} saved={saved} onToggleSave={() => {}} />);
    expect(card(false)).toContain('aria-label="Salvar imóvel"');
    expect(card(false)).toContain('aria-pressed="false"');
    expect(card(true)).toContain('aria-label="Tirar dos salvos"');
    expect(card(true)).toContain('aria-pressed="true"');
  });
});
