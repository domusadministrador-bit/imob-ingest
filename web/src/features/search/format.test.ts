import { describe, expect, it } from "vitest";
import { formatShortReais, summarizeList, typeLabels } from "./format";

describe("formatShortReais", () => {
  it("encurta valores para os botões de filtro", () => {
    expect(formatShortReais(200_000)).toBe("R$ 200 mil");
    expect(formatShortReais(1_000_000)).toBe("R$ 1 mi");
    expect(formatShortReais(1_250_000)).toBe("R$ 1,3 mi");
    expect(formatShortReais(900)).toBe("R$ 900");
  });
});

describe("summarizeList", () => {
  it("mostra o primeiro e quantos mais", () => {
    expect(summarizeList([], typeLabels)).toBe("");
    expect(summarizeList(["house"], typeLabels)).toBe("Casa");
    expect(summarizeList(["house", "land", "apartment"], typeLabels)).toBe("Casa +2");
  });
});
