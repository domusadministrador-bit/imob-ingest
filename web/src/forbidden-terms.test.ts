import { describe, expect, it } from "vitest";

// docs/05-ficha.md, seção 6.2: nenhum texto da SPA usa estes termos, sem distinção de
// maiúsculas e acentos. A busca é por palavra inteira ("parecer" não pega "aparecer").
const FORBIDDEN = [
  "imóvel seguro", "sem risco", "sem riscos", "aprovado", "recomendamos", "vale a pena",
  "oportunidade imperdível", "compre agora", "foi vendido", "vendidos", "garantimos",
  "garantido", "certificado", "score", "laudo", "valor de mercado", "parecer", "consultoria",
  "bairro perigoso",
];

// Exceções explícitas: trecho exato que contém um termo e pode aparecer.
const EXCEPTIONS = ["não é parecer"];

const fold = (s: string) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();

const sources = import.meta.glob(["./**/*.{ts,tsx}", "!./**/*.test.{ts,tsx}"], {
  query: "?raw",
  import: "default",
  eager: true,
}) as Record<string, string>;

describe("termos proibidos", () => {
  it("lê os arquivos da SPA", () => {
    expect(Object.keys(sources).length).toBeGreaterThan(5);
  });

  for (const [file, raw] of Object.entries(sources)) {
    it(file, () => {
      let text = fold(raw);
      for (const ok of EXCEPTIONS) text = text.replaceAll(fold(ok), "");
      const found = FORBIDDEN.filter((t) => new RegExp(`\\b${fold(t)}\\b`).test(text));
      expect(found).toEqual([]);
    });
  }
});
