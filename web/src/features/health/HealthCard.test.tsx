import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { HealthCard } from "./HealthCard";

describe("HealthCard", () => {
  it("mostra a situação do sistema e do banco", () => {
    const html = renderToStaticMarkup(
      <HealthCard
        loading={false}
        health={{ status: "down", database: "down", checked_at: "2026-11-11T12:00:00Z" }}
      />,
    );
    expect(html).toContain("Sistema");
    expect(html).toContain("fora do ar");
  });

  it("avisa quando a API não responde", () => {
    const html = renderToStaticMarkup(<HealthCard loading={false} error="rede" />);
    expect(html).toContain("A API não respondeu: rede");
  });

  it("mostra o carregamento", () => {
    expect(renderToStaticMarkup(<HealthCard loading />)).toContain("Consultando a API");
  });
});
