package catalog

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"
)

const header = " N° do imóvel;UF;Cidade;Bairro;Endereço;Preço;Valor de avaliação;Desconto;Financiamento;Descrição;Modalidade de venda;Link de acesso"

// listFile monta um arquivo no formato da Caixa, em Windows-1252.
func listFile(t *testing.T, generatedOn, header string, rows ...string) []byte {
	t.Helper()
	text := "\n Lista de Imóveis da Caixa;;Data de geração:;" + generatedOn + ";;;;;;;\n" + header + "\n\n"
	for _, r := range rows {
		text += r + "\n"
	}
	b, err := charmap.Windows1252.NewEncoder().Bytes([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// row monta uma linha com os valores padrão, trocando os campos informados.
func row(id string, overrides map[string]string) string {
	f := map[string]string{
		"uf": "RJ", "cidade": "ARARUAMA", "bairro": "CENTRO", "endereco": "RUA A, N. 1",
		"preco": "100.000,00", "avaliacao": "200.000,00", "desconto": "50.00", "financiamento": "Não",
		"descricao":  "Casa, 0.00 de área total, 50.00 de área privativa, 100.00 de área do terreno.",
		"modalidade": "Venda Direta Online",
		"link":       "https://venda-imoveis.caixa.gov.br/sistema/detalhe-imovel.asp?hdnimovel=" + id,
	}
	for k, v := range overrides {
		f[k] = v
	}
	return strings.Join([]string{" " + id + " ", f["uf"] + " ", f["cidade"] + " ", f["bairro"] + " ", f["endereco"] + " ",
		f["preco"], f["avaliacao"], f["desconto"], f["financiamento"], f["descricao"], f["modalidade"], f["link"]}, ";")
}

func ptr[T any](v T) *T { return &v }

func TestParseListRealSample(t *testing.T) {
	body, err := os.ReadFile("../caixa/testdata/Lista_imoveis_RJ_amostra.csv")
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseList(body)
	if err != nil {
		t.Fatal(err)
	}
	if !list.GeneratedOn.Equal(time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC)) || len(list.Items) != 5 || list.Skipped != 0 {
		t.Fatalf("lista = %v, %d imóveis, %d pulados", list.GeneratedOn, len(list.Items), list.Skipped)
	}
	got := list.Items[0]
	want := Item{
		CaixaID: "8444413568670", UF: "RJ", City: "ARARUAMA", District: "ITATIQUARA",
		Address:    "RUA WALDOMIRO MAXIMO CARVALHO, N. 106, CS 01, LT 510, QD 34",
		PriceCents: 6496297, AppraisalCents: 16400000, DiscountBP: 6039,
		Description:    "Casa, 0.00 de área total, 52.01 de área privativa, 115.00 de área do terreno, 1 vaga(s) de garagem.",
		PropertyType:   "house",
		AreaPrivateDM2: ptr[int64](5201), AreaLandDM2: ptr[int64](11500),
		ParkingSpots: ptr[int32](1),
		SaleMode:     "direct_online", SaleModeText: "Venda Direta Online",
		SourceURL: "https://venda-imoveis.caixa.gov.br/sistema/detalhe-imovel.asp?hdnimovel=8444413568670",
	}
	assertItem(t, got, want)

	if b := list.Items[1].Bedrooms; b == nil || *b != 2 {
		t.Errorf("quartos do segundo imóvel = %v, esperado 2", b)
	}
	if !list.Items[4].AcceptsFinancing {
		t.Error("o quinto imóvel aceita financiamento")
	}
	if list.Items[2].AreaTotalDM2 == nil || *list.Items[2].AreaTotalDM2 != 5846 {
		t.Errorf("área total do terceiro = %v, esperado 5846 dm²", list.Items[2].AreaTotalDM2)
	}
}

// Os 13 primeiros termos da descrição vistos na lista real de 10/11/2026.
func TestParseListPropertyTypes(t *testing.T) {
	cases := map[string]string{
		"Apartamento": "apartment", "Casa": "house", "Sobrado": "house",
		"Terreno": "land", "Gleba": "land", "Gleba Urbana": "land",
		"Prédio": "commercial", "Comercial": "commercial", "Loja": "commercial", "Sala": "commercial", "Galpão": "commercial",
		"Imóvel rural": "other", "Outros": "other",
	}
	for term, want := range cases {
		list := mustParse(t, listFile(t, "10/11/2026", header, row("1", map[string]string{"descricao": term + ", 0.00 de área total."})))
		if got := list.Items[0].PropertyType; got != want {
			t.Errorf("%q: tipo %s, esperado %s", term, got, want)
		}
	}
}

func TestParseListSaleModes(t *testing.T) {
	cases := map[string]string{
		"Venda Direta Online":       "direct_online",
		"Venda Online":              "online",
		"Leilão SFI - Edital Único": "sfi_auction",
		"Licitação Aberta":          "open_bid",
		"Venda Relâmpago":           "other",
	}
	for text, want := range cases {
		list := mustParse(t, listFile(t, "10/11/2026", header, row("1", map[string]string{"modalidade": text})))
		if got := list.Items[0]; got.SaleMode != want || got.SaleModeText != text {
			t.Errorf("%q: %s / %q, esperado %s / o texto original", text, got.SaleMode, got.SaleModeText, want)
		}
	}
}

func TestParseListRowProblems(t *testing.T) {
	list := mustParse(t, listFile(t, "10/11/2026", header,
		row("1", nil),
		row("1", map[string]string{"preco": "1,00"}),            // ID repetido: fica a primeira
		row("2", map[string]string{"link": "https://x/sem-id"}), // sem ID no link
		row("3", map[string]string{"preco": "cem mil"}),         // preço ilegível
		"   ;   ;   ;   ;   ;   ;   ;   ;   ;   ;   ;   ",       // linha em branco
		row("4", map[string]string{"descricao": "Terreno, 0.00 de área total, 0.00 de área privativa, 0.00 de área do terreno."}),
	))
	if len(list.Items) != 2 || list.Duplicates != 1 || list.Skipped != 2 {
		t.Fatalf("%d imóveis, %d repetidos, %d pulados; esperado 2, 1, 2", len(list.Items), list.Duplicates, list.Skipped)
	}
	if list.Items[0].PriceCents != 10000000 {
		t.Errorf("o ID repetido deveria manter a primeira linha, preço %d", list.Items[0].PriceCents)
	}
	land := list.Items[1]
	if land.AreaTotalDM2 != nil || land.AreaPrivateDM2 != nil || land.AreaLandDM2 != nil || land.Bedrooms != nil {
		t.Errorf("0,00 e ausência deveriam virar nulo: %+v", land)
	}
}

// Colunas mapeadas pelo nome, em qualquer ordem; coluna nova vai para Extra.
func TestParseListHeaderByName(t *testing.T) {
	reordered := " Link de acesso;Modalidade de venda;Preço;Valor de avaliação;UF;Ocupação"
	body := listFile(t, "10/11/2026", reordered,
		"https://x/?hdnimovel=99;Venda Online;1.234,56;2.000,00;sp;Ocupado")
	item := mustParse(t, body).Items[0]
	if item.CaixaID != "99" || item.SaleMode != "online" || item.PriceCents != 123456 || item.UF != "SP" {
		t.Errorf("item = %+v", item)
	}
	if item.Extra["Ocupação"] != "Ocupado" {
		t.Errorf("coluna desconhecida = %v", item.Extra)
	}
}

func TestParseListRejectsOtherFiles(t *testing.T) {
	cases := map[string][]byte{
		"sem data":      []byte("a;b\n1;2\n"),
		"sem cabeçalho": listFile(t, "10/11/2026", " UF;Cidade"),
	}
	for name, body := range cases {
		if _, err := ParseList(body); !errors.Is(err, ErrNotAList) {
			t.Errorf("%s: erro %v, esperado ErrNotAList", name, err)
		}
	}
}

// O decodificador escrito à mão bate com o golang.org/x/text nos 256 bytes.
func TestDecodeWindows1252MatchesXText(t *testing.T) {
	for b := 0; b < 256; b++ {
		want, err := charmap.Windows1252.NewDecoder().Bytes([]byte{byte(b)})
		if err != nil {
			t.Fatal(err)
		}
		if got := decodeWindows1252([]byte{byte(b)}); got != string(want) {
			t.Errorf("byte 0x%02X: %q, esperado %q", b, got, want)
		}
	}
}

func TestFold(t *testing.T) {
	cases := map[string]string{
		"Alta Floresta D'Oeste":     "ALTA FLORESTA D OESTE",
		"  São  José   dos Campos ": "SAO JOSE DOS CAMPOS",
		"Embu-Guaçu":                "EMBU GUACU",
		"ARARUAMA":                  "ARARUAMA",
	}
	for in, want := range cases {
		if got := Fold(in); got != want {
			t.Errorf("Fold(%q) = %q, esperado %q", in, got, want)
		}
	}
}

func mustParse(t *testing.T, body []byte) List {
	t.Helper()
	list, err := ParseList(body)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func assertItem(t *testing.T, got, want Item) {
	t.Helper()
	if got.CaixaID != want.CaixaID || got.UF != want.UF || got.City != want.City || got.District != want.District ||
		got.Address != want.Address || got.PriceCents != want.PriceCents || got.AppraisalCents != want.AppraisalCents ||
		got.DiscountBP != want.DiscountBP || got.AcceptsFinancing != want.AcceptsFinancing ||
		got.Description != want.Description || got.PropertyType != want.PropertyType ||
		got.SaleMode != want.SaleMode || got.SaleModeText != want.SaleModeText || got.SourceURL != want.SourceURL ||
		!eqPtr(got.AreaTotalDM2, want.AreaTotalDM2) || !eqPtr(got.AreaPrivateDM2, want.AreaPrivateDM2) ||
		!eqPtr(got.AreaLandDM2, want.AreaLandDM2) || !eqPtr(got.Bedrooms, want.Bedrooms) ||
		!eqPtr(got.ParkingSpots, want.ParkingSpots) || len(got.Extra) != len(want.Extra) {
		t.Errorf("item:\n got %+v\nwant %+v", got, want)
	}
}

func eqPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
