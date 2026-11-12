package geo

import (
	"cmp"
	"context"
	"slices"
)

// PrecisionCount é o número de imóveis ativos de uma UF com uma precisão.
type PrecisionCount struct {
	UF        string
	Precision string
	Listings  int
}

// QualityRow é uma linha da tela de qualidade: uma UF, ou o total do país.
type QualityRow struct {
	UF       string
	Total    int
	ByLevel  map[string]int // imóveis por precisão
	Pinpoint int            // número, número aproximado ou rua
}

// PinpointPercent é a parte com número, número aproximado ou rua, em pontos percentuais
// com uma casa (meta da Etapa 2: 70).
func (r QualityRow) PinpointPercent() float64 {
	if r.Total == 0 {
		return 0
	}
	return float64(r.Pinpoint*1000/r.Total) / 10
}

// Quality é o que a tela de qualidade da localização mostra.
type Quality struct {
	UFs   []QualityRow // só UFs com imóveis ativos, em ordem alfabética
	Total QualityRow
	Queue map[string]int // tarefas do geocodificador por situação
}

// BuildQuality junta as contagens por UF e precisão no resumo da tela.
func BuildQuality(counts []PrecisionCount, queue map[string]int) Quality {
	q := Quality{Total: QualityRow{UF: "Brasil", ByLevel: map[string]int{}}, Queue: queue}
	byUF := map[string]*QualityRow{}
	for _, c := range counts {
		row := byUF[c.UF]
		if row == nil {
			row = &QualityRow{UF: c.UF, ByLevel: map[string]int{}}
			byUF[c.UF] = row
		}
		for _, r := range []*QualityRow{row, &q.Total} {
			r.Total += c.Listings
			r.ByLevel[c.Precision] += c.Listings
			if pinpoint(c.Precision) {
				r.Pinpoint += c.Listings
			}
		}
	}
	for _, row := range byUF {
		q.UFs = append(q.UFs, *row)
	}
	slices.SortFunc(q.UFs, func(a, b QualityRow) int { return cmp.Compare(a.UF, b.UF) })
	return q
}

func pinpoint(precision string) bool {
	return precision == PrecisionNumber || precision == PrecisionNumberApprox || precision == PrecisionStreet
}

// Admin é o caso de uso da tela de qualidade da localização.
type Admin struct {
	r QualityReader
}

// NewAdmin monta o caso de uso.
func NewAdmin(r QualityReader) *Admin { return &Admin{r: r} }

// Quality monta o resumo.
func (a *Admin) Quality(ctx context.Context) (Quality, error) {
	counts, err := a.r.PrecisionCounts(ctx)
	if err != nil {
		return Quality{}, err
	}
	queue, err := a.r.QueueCounts(ctx)
	if err != nil {
		return Quality{}, err
	}
	return BuildQuality(counts, queue), nil
}
