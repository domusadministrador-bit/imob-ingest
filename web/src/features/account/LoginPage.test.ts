import { describe, expect, it } from "vitest";
import { validateLoginSearch } from "./LoginPage";

describe("validateLoginSearch", () => {
  it("só volta para caminhos do próprio site", () => {
    expect(validateLoginSearch({ volta: "/salvos" })).toEqual({ volta: "/salvos" });
    expect(validateLoginSearch({ volta: "/?uf=RJ&sel=1" })).toEqual({ volta: "/?uf=RJ&sel=1" });
    expect(validateLoginSearch({ volta: "https://outro.site" })).toEqual({});
    expect(validateLoginSearch({ volta: "//outro.site" })).toEqual({});
    expect(validateLoginSearch({})).toEqual({});
  });
});
