package search

import (
	"slices"
	"strings"
	"time"
	"unicode"
)

// NewWindow: imóvel que entrou na lista nos últimos 7 dias ganha o selo de novidade;
// queda de preço nesse período ganha o selo de queda.
const NewWindow = 7 * 24 * time.Hour

// Row é um imóvel como o repositório devolve.
type Row struct {
	ID               string
	CaixaID          string
	UF               string
	City             string // como vem na lista da Caixa
	District         string // como vem na lista da Caixa
	CityIBGE         *int32 // código do município no IBGE; nulo se não casou
	CityName         string // nome do município no IBGE; vazio se não casou
	PriceCents       int64
	AppraisalCents   int64
	DiscountBP       int32
	AcceptsFinancing bool
	PropertyType     string
	AreaTotalDM2     *int64
	AreaPrivateDM2   *int64
	AreaLandDM2      *int64
	Bedrooms         *int32
	ParkingSpots     *int32
	SaleMode         string
	FirstSeenOn      time.Time
	FromInitialLoad  bool
	Lat, Lon         *float64
	Precision        string
	RadiusM          *int32
	PriceDropped     bool
	SourceURL        string // anúncio na Caixa ("Ver na Caixa")
}

// Location é onde o imóvel fica, com a precisão declarada.
type Location struct {
	Lat, Lon  float64
	Precision string
	RadiusM   *int32
}

// Exact informa se o ponto pode aparecer como pino. Com precisão de bairro ou pior, o
// mapa mostra uma área (AGENTS.md, seção 2, regra 8).
func (l Location) Exact() bool {
	return slices.Contains(exactPrecisions, l.Precision)
}

// Summary é o card de um imóvel na busca.
type Summary struct {
	Row
	CityLabel     string // nome para mostrar: o do IBGE quando a cidade casou
	DistrictLabel string
	AreaDM2       *int64 // área principal: privativa, senão total, senão do terreno
	IsNew         bool
	Location      *Location // nulo quando o imóvel ainda não foi localizado
}

func summarize(r Row, recentSince time.Time) Summary {
	s := Summary{Row: r, CityLabel: DisplayCity(r.City, r.CityName), DistrictLabel: TitleCase(r.District),
		IsNew: !r.FromInitialLoad && !r.FirstSeenOn.Before(recentSince)}
	switch {
	case r.AreaPrivateDM2 != nil:
		s.AreaDM2 = r.AreaPrivateDM2
	case r.AreaTotalDM2 != nil:
		s.AreaDM2 = r.AreaTotalDM2
	default:
		s.AreaDM2 = r.AreaLandDM2
	}
	if r.Lat != nil && r.Lon != nil && r.Precision != "" && r.Precision != "none" {
		s.Location = &Location{Lat: *r.Lat, Lon: *r.Lon, Precision: r.Precision, RadiusM: r.RadiusM}
	}
	return s
}

// Palavras que ficam em minúsculas no meio de um nome.
var lowerWords = map[string]bool{"DE": true, "DA": true, "DO": true, "DAS": true, "DOS": true, "E": true, "D": true}

// TitleCase deixa um nome da lista ("CAMPO GRANDE DO SUL") com cara de nome
// ("Campo Grande do Sul"). Acentos que a lista não traz não voltam.
func TitleCase(s string) string {
	words := strings.Fields(strings.ToUpper(s))
	for i, w := range words {
		if i > 0 && lowerWords[w] {
			words[i] = strings.ToLower(w)
			continue
		}
		r := []rune(strings.ToLower(w))
		for j, c := range r { // primeira letra, mesmo depois de parêntese: "(IGUABINHA)" → "(Iguabinha)"
			if unicode.IsLetter(c) {
				r[j] = unicode.ToUpper(c)
				break
			}
		}
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

// DisplayCity usa o nome do IBGE, com acento, quando ele é o mesmo da lista. No DF a lista
// traz a região administrativa (Samambaia), não Brasília: fica o nome da lista.
func DisplayCity(city, ibgeName string) string {
	if ibgeName != "" && fold(ibgeName) == fold(city) {
		return ibgeName
	}
	return TitleCase(city)
}
