import { describe, expect, it } from "vitest";
import { formatArea, formatDate, formatMoney, formatPercent } from "./format";
import { activeFilterCount, inList, NO_FILTERS, toApiFilters, toggleInList, validateSearch } from "./params";

describe("validateSearch", () => {
  it("lê os filtros e ignora valores estranhos", () => {
    const p = validateSearch({
      uf: "rj",
      city: "NITEROI",
      minPrice: "150000",
      maxPrice: "abc",
      beds: "-1",
      sort: "price",
      fin: "talvez",
      lat: "-22.9",
      z: "11",
      view: "map",
    });
    expect(p).toEqual({ uf: "RJ", city: "NITEROI", minPrice: 150000, sort: "price", lat: -22.9, z: 11, view: "map" });
  });
});

describe("toApiFilters", () => {
  it("converte reais para centavos e o financiamento para true/false", () => {
    expect(toApiFilters({ uf: "SP", minPrice: 150000.5, maxPrice: 300000, fin: "nao", minDiscount: 40, beds: 2 })).toEqual({
      uf: "SP",
      min_price: 15000050,
      max_price: 30000000,
      financing: "false",
      min_discount: 40,
      bedrooms: 2,
    });
  });
});

describe("listas na URL", () => {
  it("liga e desliga valores", () => {
    expect(toggleInList(undefined, "house")).toBe("house");
    expect(toggleInList("house,land", "house")).toBe("land");
    expect(toggleInList("land", "land")).toBeUndefined();
    expect(inList("house,land", "land")).toBe(true);
  });
});

describe("formatação", () => {
  it("formata dinheiro, desconto, área e data", () => {
    expect(formatMoney(6496297).replace(/\s/g, " ")).toBe("R$ 64.962,97");
    expect(formatPercent(6039)).toBe("60,39%");
    expect(formatPercent(5000)).toBe("50%");
    expect(formatArea(52.01)).toBe("52,01 m²");
    expect(formatDate("2026-11-06")).toBe("06/11/2026");
  });
});

describe("activeFilterCount", () => {
  it("conta filtros, sem lugar, ordem e mapa", () => {
    expect(activeFilterCount({ uf: "RJ", sort: "price", lat: 1, type: "house,land", maxPrice: 200000, fin: "sim" })).toBe(3);
    expect(activeFilterCount({ ...{ type: "house", beds: 2 }, ...NO_FILTERS })).toBe(0);
  });
});
