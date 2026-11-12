package catalog

// City é um município do IBGE.
type City struct {
	IBGECode int32
	UF       string
	Name     string
}

// CityIndex acha o código do IBGE pelo nome da cidade como vem na lista.
type CityIndex map[string]map[string]int32 // UF → nome normalizado → código

// brasilia é o único município do DF. A lista da Caixa usa as regiões administrativas
// (Samambaia, Ceilândia, Taguatinga...) no lugar da cidade.
const brasilia = 5300108

// cityAliases são grafias da lista diferentes da do IBGE, vistas na lista real de
// 10/11/2026. Distritos não entram: não se chuta o município.
var cityAliases = map[string]map[string]string{
	"PA": {"SANTA ISABEL DO PARA": "SANTA IZABEL DO PARA"},
	"MT": {"SANTO ANTONIO DO LEVERGER": "SANTO ANTONIO DE LEVERGER"},
}

// NewCityIndex monta o índice a partir dos municípios.
func NewCityIndex(cities []City) CityIndex {
	idx := CityIndex{}
	for _, c := range cities {
		if idx[c.UF] == nil {
			idx[c.UF] = map[string]int32{}
		}
		idx[c.UF][Fold(c.Name)] = c.IBGECode
	}
	return idx
}

// Resolve devolve o código do município, ou nulo quando o nome não casa com nenhum.
func (idx CityIndex) Resolve(uf, city string) *int32 {
	if uf == "DF" {
		code := int32(brasilia)
		return &code
	}
	name := Fold(city)
	if alias, ok := cityAliases[uf][name]; ok {
		name = alias
	}
	code, ok := idx[uf][name]
	if !ok {
		return nil
	}
	return &code
}
