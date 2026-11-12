package geo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
)

// ListingAddress é o que o geo precisa de um imóvel para localizá-lo.
type ListingAddress struct {
	ID       string // UUID do imóvel
	UF       string
	City     string // como vem na lista
	District string
	Address  string
	CityIBGE *int32
	CityName string // nome do município no IBGE; vazio quando a cidade não casou
}

// Input é a linha enviada ao geocodebr (docs/04-dados-caixa.md, seção 6.1). A lista não
// tem CEP, então ele não vai.
type Input struct {
	Logradouro string `json:"logradouro"`
	Numero     *int   `json:"numero"`
	Localidade string `json:"localidade"`
	Municipio  string `json:"municipio"`
	Estado     string `json:"estado"`
}

// Job é uma tarefa para o geocodificador e a chave do prédio do imóvel.
type Job struct {
	ListingID   string
	Input       Input
	InputJSON   []byte
	InputHash   string // muda quando o endereço muda: aí a localização é refeita
	BuildingKey string
}

// NewJob monta a tarefa de um imóvel.
func NewJob(l ListingAddress) Job {
	addr := ParseAddress(l.Address)
	in := Input{
		Logradouro: addr.Street,
		Numero:     addr.NumberInt,
		Localidade: CleanLocality(l.District),
		Municipio:  municipality(l),
		Estado:     l.UF,
	}
	raw, _ := json.Marshal(in) // tipos simples: não falha
	sum := sha256.Sum256(raw)
	return Job{ListingID: l.ID, Input: in, InputJSON: raw, InputHash: hex.EncodeToString(sum[:]),
		BuildingKey: BuildingKey(l.CityIBGE, addr)}
}

// municipality usa o nome do IBGE quando a cidade casou. No DF, a lista traz a região
// administrativa no lugar da cidade; o município é Brasília.
func municipality(l ListingAddress) string {
	switch {
	case l.UF == "DF":
		return "BRASILIA"
	case l.CityName != "":
		return Fold(l.CityName)
	default:
		return CleanLocality(l.City)
	}
}

// Precisão declarada (listings.geo_precision).
const (
	PrecisionNumber       = "number"
	PrecisionNumberApprox = "number_approx"
	PrecisionStreet       = "street"
	PrecisionDistrict     = "district"
	PrecisionCity         = "city"
	PrecisionNone         = "none"
)

// precisions traduz a precisão do geocodebr (seção 6.1 do doc 04).
var precisions = map[string]string{
	"numero":            PrecisionNumber,
	"numero_aproximado": PrecisionNumberApprox,
	"logradouro":        PrecisionStreet,
	"cep":               PrecisionStreet,
	"localidade":        PrecisionDistrict,
	"municipio":         PrecisionCity,
}

// Result é o que o contêiner do geocodebr grava em geocode_jobs.result.
type Result struct {
	Lat                *float64 `json:"lat"`
	Lon                *float64 `json:"lon"`
	Precisao           string   `json:"precisao"`
	DesvioMetros       *float64 `json:"desvio_metros"`
	EnderecoEncontrado string   `json:"endereco_encontrado"`
	CodSetor           string   `json:"cod_setor"`
	ContagemCNEFE      *float64 `json:"contagem_cnefe"`
	TipoResultado      string   `json:"tipo_resultado"`
}

// Location é a localização de um imóvel, pronta para gravar em listings.
type Location struct {
	ListingID      string
	Lat, Lon       *float64
	Precision      string
	RadiusM        *int32
	MatchedAddress string
	Found          bool // o cadastro confirmou ao menos a rua
	CensusSector   string
	AddressCount   *int32
}

// Locate traduz o resultado de uma tarefa. Tarefa que falhou, resultado ilegível ou sem
// coordenadas viram precisão none: o imóvel não aparece como pino.
func Locate(listingID string, failed bool, raw []byte) Location {
	loc := Location{ListingID: listingID, Precision: PrecisionNone}
	var r Result
	if failed || len(raw) == 0 || json.Unmarshal(raw, &r) != nil || r.Lat == nil || r.Lon == nil {
		return loc
	}
	p, ok := precisions[r.Precisao]
	if !ok {
		return loc
	}
	loc.Lat, loc.Lon, loc.Precision = r.Lat, r.Lon, p
	loc.Found = p == PrecisionNumber || p == PrecisionNumberApprox || p == PrecisionStreet
	loc.MatchedAddress, loc.CensusSector = r.EnderecoEncontrado, r.CodSetor
	loc.RadiusM = roundPtr(r.DesvioMetros)
	loc.AddressCount = roundPtr(r.ContagemCNEFE)
	return loc
}

func roundPtr(v *float64) *int32 {
	if v == nil || math.IsNaN(*v) || *v < 0 || *v > math.MaxInt32 {
		return nil
	}
	n := int32(math.Round(*v))
	return &n
}
