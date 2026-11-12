package geo

import "testing"

func intPtr(v int) *int { return &v }

// Endereços no formato da lista real de 10/11/2026.
func TestParseAddress(t *testing.T) {
	cases := []struct {
		raw  string
		want Address
	}{
		{"RUA WALDOMIRO MAXIMO CARVALHO, N. 106, CS 01, LT 510, QD 34",
			Address{Street: "RUA WALDOMIRO MAXIMO CARVALHO", Number: "106", NumberInt: intPtr(106), Complement: "CS 01, LT 510, QD 34"}},
		{"RODOVIA EDVAL LEMOS SANTOS, N. SN, CS 53 QD UNICA",
			Address{Street: "RODOVIA EDVAL LEMOS SANTOS", Complement: "CS 53 QD UNICA"}},
		{"RUA PROJETADA 13, N. S/N, QD B4, LT 05", Address{Street: "RUA PROJETADA 13", Complement: "QD B4, LT 05"}},
		{"ESTRADA DE SAO VICENTE, N. SN, Apto ., UNID 12", Address{Street: "ESTRADA DE SAO VICENTE", Complement: "Apto ., UNID 12"}},
		{"RUA CESAR AUGUSTO ALVES FERREIRA, N. 0, LT 34 QD 25", Address{Street: "RUA CESAR AUGUSTO ALVES FERREIRA", Complement: "LT 34 QD 25"}},
		{"R REX, N. 100, QD17-A, LT375", Address{Street: "RUA REX", Number: "100", NumberInt: intPtr(100), Complement: "QD17-A, LT375"}},
		{"Av. Brasil, N. 32-B", Address{Street: "AVENIDA BRASIL", Number: "32B", NumberInt: intPtr(32)}},
		{"RUA MARIO DOS REIS PEREIRA, N. 3-25, Apto 1124", Address{Street: "RUA MARIO DOS REIS PEREIRA", Number: "3-25", Complement: "Apto 1124"}},
		{"RUA LOLITA RODRIGUES (ANTIGA RUA PROJETADA 2), N. 285, Apto 102, BL 07",
			Address{Street: "RUA LOLITA RODRIGUES", Number: "285", NumberInt: intPtr(285), Complement: "Apto 102, BL 07"}},
		{"RUA DOM PEDRO, Nº 036", Address{Street: "RUA DOM PEDRO", Number: "36", NumberInt: intPtr(36)}},
		{"RUA S/N, N. S/Nº", Address{Street: "RUA S/N"}},
		{"QD 23 LT 09, Apto 105, RUA 17", Address{Street: "QUADRA 23 LT 09", Complement: "Apto 105, RUA 17"}},
		{"RODOVIA AM-010, KM 13", Address{Street: "RODOVIA AM 010", Complement: "KM 13"}},
		{"AL-101 SUL, N. 50", Address{Street: "AL 101 SUL", Number: "50", NumberInt: intPtr(50)}},
		{"PRAÇA DA SÉ, N. 1", Address{Street: "PRACA DA SE", Number: "1", NumberInt: intPtr(1)}},
		{"RUA B, N. 0SN, CASA 2", Address{Street: "RUA B", Complement: "CASA 2"}},
		{"RUA C, N. S/N.º", Address{Street: "RUA C"}},
		{"RUA D, N. LT 11, QD 3", Address{Street: "RUA D", Complement: "LT 11, QD 3"}},
	}
	for _, c := range cases {
		got := ParseAddress(c.raw)
		if got.Street != c.want.Street || got.Number != c.want.Number || got.Complement != c.want.Complement ||
			(got.NumberInt == nil) != (c.want.NumberInt == nil) || (got.NumberInt != nil && *got.NumberInt != *c.want.NumberInt) {
			t.Errorf("ParseAddress(%q)\n got %+v (número %v)\nwant %+v (número %v)", c.raw, got, deref(got.NumberInt), c.want, deref(c.want.NumberInt))
		}
	}
}

func deref(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func TestBuildingKey(t *testing.T) {
	rio := int32(3304557)
	if got := BuildingKey(&rio, ParseAddress("AV. RIO BRANCO, N. 156, Apto 101")); got != "3304557|AVENIDA RIO BRANCO|156" {
		t.Errorf("chave = %q", got)
	}
	// Mesmo prédio escrito de dois jeitos: mesma chave.
	if a, b := BuildingKey(&rio, ParseAddress("AVENIDA RIO BRANCO, N. 156, Apto 202")), BuildingKey(&rio, ParseAddress("Av Rio Branco, Nº 156")); a != b {
		t.Errorf("chaves diferentes para o mesmo prédio: %q e %q", a, b)
	}
	if got := BuildingKey(&rio, ParseAddress("RUA A, N. SN, LT 5")); got != "" {
		t.Errorf("sem número não tem chave, veio %q", got)
	}
	if got := BuildingKey(nil, ParseAddress("RUA A, N. 5")); got != "" {
		t.Errorf("sem município não tem chave, veio %q", got)
	}
}

func TestCleanLocality(t *testing.T) {
	if got := CleanLocality("BANANEIRAS (IGUABINHA)"); got != "BANANEIRAS" {
		t.Errorf("CleanLocality = %q", got)
	}
}
