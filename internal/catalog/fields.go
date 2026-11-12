package catalog

import (
	"regexp"
	"strconv"
	"strings"
)

// parseRow monta o Item de uma linha. ok é falso quando a linha não tem ID válido no
// link ou quando preço ou avaliação não podem ser lidos.
func parseRow(record []string, header map[string]int, unknown map[int]string) (Item, bool) {
	get := func(col string) string {
		if i, ok := header[col]; ok && i < len(record) {
			return record[i]
		}
		return ""
	}
	link := get(colLink)
	m := reListingID.FindStringSubmatch(link)
	if m == nil {
		return Item{}, false
	}
	price, ok1 := parseMoney(get(colPrice))
	appraisal, ok2 := parseMoney(get(colAppraisal))
	if !ok1 || !ok2 {
		return Item{}, false
	}
	discount, _ := parseHundredths(get(colDiscount))
	description := get(colDescription)
	modeText := get(colSaleMode)

	item := Item{
		CaixaID:          m[1],
		UF:               strings.ToUpper(get(colUF)),
		City:             get(colCity),
		District:         get(colDistrict),
		Address:          get(colAddress),
		PriceCents:       price,
		AppraisalCents:   appraisal,
		DiscountBP:       int32(discount),
		AcceptsFinancing: Fold(get(colFinancing)) == "SIM",
		Description:      description,
		PropertyType:     propertyType(description),
		AreaTotalDM2:     area(description, reAreaTotal),
		AreaPrivateDM2:   area(description, reAreaPrivate),
		AreaLandDM2:      area(description, reAreaLand),
		Bedrooms:         count(description, reBedrooms),
		ParkingSpots:     count(description, reParking),
		SaleMode:         saleMode(modeText),
		SaleModeText:     modeText,
		SourceURL:        link,
	}
	for i, name := range unknown {
		if i < len(record) && record[i] != "" {
			if item.Extra == nil {
				item.Extra = map[string]string{}
			}
			item.Extra[name] = record[i]
		}
	}
	return item, true
}

// parseMoney lê "64.962,97" (milhar com ponto, decimal com vírgula) em centavos.
func parseMoney(s string) (int64, bool) {
	whole, frac, found := strings.Cut(strings.ReplaceAll(s, ".", ""), ",")
	if !found || len(frac) != 2 || whole == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(whole+frac, 10, 64)
	return v, err == nil && v >= 0
}

// parseHundredths lê um decimal com ponto ("60.39", "52.01", "5.5") em centésimos.
func parseHundredths(s string) (int64, bool) {
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(frac) > 2 {
		return 0, false
	}
	frac += strings.Repeat("0", 2-len(frac))
	v, err := strconv.ParseInt(whole+frac, 10, 64)
	return v, err == nil && v >= 0
}

var (
	reAreaTotal   = regexp.MustCompile(`([\d.]+) de área total`)
	reAreaPrivate = regexp.MustCompile(`([\d.]+) de área privativa`)
	reAreaLand    = regexp.MustCompile(`([\d.]+) de área do terreno`)
	reBedrooms    = regexp.MustCompile(`(\d+) qto\(s\)`)
	reParking     = regexp.MustCompile(`(\d+) vaga\(s\) de garagem`)
)

// area lê uma das áreas da descrição em dm². 0,00 quer dizer ausente (seção 3.3).
func area(description string, re *regexp.Regexp) *int64 {
	m := re.FindStringSubmatch(description)
	if m == nil {
		return nil
	}
	v, ok := parseHundredths(m[1])
	if !ok || v == 0 {
		return nil
	}
	return &v
}

// count lê quartos ou vagas, só quando a descrição informa. Não estima.
func count(description string, re *regexp.Regexp) *int32 {
	m := re.FindStringSubmatch(description)
	if m == nil {
		return nil
	}
	v, err := strconv.ParseInt(m[1], 10, 32)
	if err != nil {
		return nil
	}
	n := int32(v)
	return &n
}

// Tipo pelo primeiro termo da descrição (docs/04-dados-caixa.md, seção 3.3).
var propertyTypes = map[string]string{
	"APARTAMENTO":  "apartment",
	"CASA":         "house",
	"SOBRADO":      "house",
	"TERRENO":      "land",
	"GLEBA":        "land",
	"GLEBA URBANA": "land",
	"PREDIO":       "commercial",
	"COMERCIAL":    "commercial",
	"LOJA":         "commercial",
	"SALA":         "commercial",
	"GALPAO":       "commercial",
}

func propertyType(description string) string {
	first, _, _ := strings.Cut(description, ",")
	if t, ok := propertyTypes[Fold(first)]; ok {
		return t
	}
	return "other"
}

// Modalidades conhecidas (seção 3.4). Texto desconhecido vira other e o admin mostra.
var saleModes = map[string]string{
	"VENDA DIRETA ONLINE":     "direct_online",
	"VENDA ONLINE":            "online",
	"LEILAO SFI EDITAL UNICO": "sfi_auction",
	"LICITACAO ABERTA":        "open_bid",
}

func saleMode(text string) string {
	if m, ok := saleModes[Fold(text)]; ok {
		return m
	}
	return "other"
}
