// Package catalog transforma a lista diária da Caixa em catálogo: imóveis, histórico de
// preço e eventos (docs/04-dados-caixa.md, seções 3 e 4).
package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

// ErrNotAList indica que o arquivo não tem o formato da lista da Caixa.
var ErrNotAList = errors.New("arquivo não tem o formato da lista da Caixa")

// Item é um imóvel como aparece num arquivo da lista.
type Item struct {
	CaixaID          string
	UF               string
	City             string
	District         string
	Address          string
	PriceCents       int64
	AppraisalCents   int64
	DiscountBP       int32 // centésimos de ponto percentual: 60,39% = 6039
	AcceptsFinancing bool
	Description      string
	PropertyType     string // house, apartment, land, commercial, other
	AreaTotalDM2     *int64 // dm²: 52,01 m² = 5201. Nulo quando a lista traz 0,00
	AreaPrivateDM2   *int64
	AreaLandDM2      *int64
	Bedrooms         *int32 // nulo quando a descrição não informa
	ParkingSpots     *int32
	SaleMode         string // direct_online, online, sfi_auction, open_bid, other
	SaleModeText     string // o texto como veio
	SourceURL        string
	Extra            map[string]string // colunas que o leitor não conhece
}

// List é um arquivo lido.
type List struct {
	GeneratedOn time.Time // data de geração informada pela Caixa, à meia-noite UTC
	Items       []Item
	Skipped     int // linhas sem ID válido ou com número ilegível
	Duplicates  int // IDs repetidos no mesmo arquivo; fica a primeira linha
}

// Colunas, pelo nome do cabeçalho (docs/04-dados-caixa.md, seção 3.2).
const (
	colNumber      = "N° do imóvel" // não usada: pode vir em notação científica
	colUF          = "UF"
	colCity        = "Cidade"
	colDistrict    = "Bairro"
	colAddress     = "Endereço"
	colPrice       = "Preço"
	colAppraisal   = "Valor de avaliação"
	colDiscount    = "Desconto"
	colFinancing   = "Financiamento"
	colDescription = "Descrição"
	colSaleMode    = "Modalidade de venda"
	colLink        = "Link de acesso"
)

var (
	reGeneratedOn = regexp.MustCompile(`Data de gera[^;]*;\s*(\d{2})/(\d{2})/(\d{4})`)
	reListingID   = regexp.MustCompile(`hdnimovel=(\d+)`)
)

// ParseList lê um arquivo da lista. Linha com problema é pulada e contada, não derruba
// o arquivo; o arquivo só é recusado quando não tem o formato da lista.
func ParseList(body []byte) (List, error) {
	text := decodeWindows1252(body)
	m := reGeneratedOn.FindStringSubmatch(text)
	if m == nil {
		return List{}, fmt.Errorf("%w: sem a data de geração", ErrNotAList)
	}
	generatedOn, err := time.Parse("2006-01-02", m[3]+"-"+m[2]+"-"+m[1])
	if err != nil {
		return List{}, fmt.Errorf("%w: data de geração inválida", ErrNotAList)
	}

	r := csv.NewReader(strings.NewReader(text))
	r.Comma = ';'
	r.LazyQuotes = true
	r.FieldsPerRecord = -1

	list := List{GeneratedOn: generatedOn}
	var header map[string]int
	var unknown map[int]string
	seen := map[string]bool{}
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return List{}, fmt.Errorf("%w: %v", ErrNotAList, err)
		}
		for i := range record {
			record[i] = strings.TrimSpace(record[i])
		}
		if header == nil {
			header, unknown = parseHeader(record)
			continue
		}
		if isBlank(record) {
			continue
		}
		item, ok := parseRow(record, header, unknown)
		switch {
		case !ok:
			list.Skipped++
		case seen[item.CaixaID]:
			list.Duplicates++
		default:
			seen[item.CaixaID] = true
			list.Items = append(list.Items, item)
		}
	}
	if header == nil {
		return List{}, fmt.Errorf("%w: cabeçalho sem as colunas %q e %q", ErrNotAList, colLink, colSaleMode)
	}
	return list, nil
}

// parseHeader devolve o mapa nome → posição quando a linha é o cabeçalho, e nil quando
// não é. Coluna fora da lista conhecida vai para Extra.
func parseHeader(record []string) (map[string]int, map[int]string) {
	header := map[string]int{}
	for i, name := range record {
		if name != "" {
			header[name] = i
		}
	}
	if _, ok := header[colLink]; !ok {
		return nil, nil
	}
	if _, ok := header[colSaleMode]; !ok {
		return nil, nil
	}
	known := map[string]bool{colNumber: true, colUF: true, colCity: true, colDistrict: true,
		colAddress: true, colPrice: true, colAppraisal: true, colDiscount: true,
		colFinancing: true, colDescription: true, colSaleMode: true, colLink: true}
	unknown := map[int]string{}
	for name, i := range header {
		if !known[name] {
			unknown[i] = name
		}
	}
	return header, unknown
}

func isBlank(record []string) bool {
	for _, f := range record {
		if f != "" {
			return false
		}
	}
	return true
}
