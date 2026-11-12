package geo

import (
	"testing"
)

func TestNewJob(t *testing.T) {
	rio := int32(3304557)
	job := NewJob(ListingAddress{ID: "id-1", UF: "RJ", City: "RIO DE JANEIRO", District: "CAMPO GRANDE (ZONA OESTE)",
		Address: "R. ITAPUCA, N. 120, Apto 301, BL 2", CityIBGE: &rio, CityName: "Rio de Janeiro"})
	in := job.Input
	if in.Logradouro != "RUA ITAPUCA" || in.Numero == nil || *in.Numero != 120 || in.Localidade != "CAMPO GRANDE" ||
		in.Municipio != "RIO DE JANEIRO" || in.Estado != "RJ" {
		t.Errorf("entrada = %+v", in)
	}
	if job.BuildingKey != "3304557|RUA ITAPUCA|120" || job.InputHash == "" || len(job.InputJSON) == 0 {
		t.Errorf("tarefa = %+v", job)
	}

	same := NewJob(ListingAddress{ID: "id-1", UF: "RJ", City: "RIO DE JANEIRO", District: "CAMPO GRANDE (ZONA OESTE)",
		Address: "R. ITAPUCA, N. 120, Apto 301, BL 2", CityIBGE: &rio, CityName: "Rio de Janeiro"})
	moved := NewJob(ListingAddress{ID: "id-1", UF: "RJ", City: "RIO DE JANEIRO", District: "CAMPO GRANDE",
		Address: "R. ITAPUCA, N. 122", CityIBGE: &rio, CityName: "Rio de Janeiro"})
	if same.InputHash != job.InputHash || moved.InputHash == job.InputHash {
		t.Error("o hash muda só quando o endereço muda")
	}
}

func TestNewJobMunicipality(t *testing.T) {
	df := NewJob(ListingAddress{UF: "DF", City: "SAMAMBAIA", District: "SAMAMBAIA SUL", Address: "QUADRA 302, N. SN"})
	if df.Input.Municipio != "BRASILIA" {
		t.Errorf("DF: município = %q, esperado BRASILIA", df.Input.Municipio)
	}
	unmatched := NewJob(ListingAddress{UF: "PE", City: "TERRA VERMELHA (DISTRITO)", Address: "RUA A, N. 1"})
	if unmatched.Input.Municipio != "TERRA VERMELHA" || unmatched.BuildingKey != "" {
		t.Errorf("cidade sem código: %+v", unmatched)
	}
}

func TestLocate(t *testing.T) {
	cases := []struct {
		name      string
		failed    bool
		raw       string
		precision string
		found     bool
	}{
		{"no número", false, `{"lat":-22.9,"lon":-43.5,"precisao":"numero","desvio_metros":12.4,"endereco_encontrado":"RUA ITAPUCA, 120","cod_setor":"330455705","contagem_cnefe":48}`, PrecisionNumber, true},
		{"número aproximado", false, `{"lat":-22.9,"lon":-43.5,"precisao":"numero_aproximado"}`, PrecisionNumberApprox, true},
		{"só a rua", false, `{"lat":-22.9,"lon":-43.5,"precisao":"logradouro"}`, PrecisionStreet, true},
		{"pelo CEP", false, `{"lat":-22.9,"lon":-43.5,"precisao":"cep"}`, PrecisionStreet, true},
		{"bairro", false, `{"lat":-22.9,"lon":-43.5,"precisao":"localidade","desvio_metros":1500}`, PrecisionDistrict, false},
		{"município", false, `{"lat":-22.9,"lon":-43.5,"precisao":"municipio"}`, PrecisionCity, false},
		{"tarefa falhou", true, ``, PrecisionNone, false},
		{"sem coordenadas", false, `{"precisao":"numero"}`, PrecisionNone, false},
		{"precisão desconhecida", false, `{"lat":1,"lon":1,"precisao":"bairro"}`, PrecisionNone, false},
		{"JSON ilegível", false, `{`, PrecisionNone, false},
	}
	for _, c := range cases {
		loc := Locate("id", c.failed, []byte(c.raw))
		if loc.Precision != c.precision || loc.Found != c.found {
			t.Errorf("%s: precisão %s, found %v; esperado %s, %v", c.name, loc.Precision, loc.Found, c.precision, c.found)
		}
		if c.precision == PrecisionNone && (loc.Lat != nil || loc.Lon != nil) {
			t.Errorf("%s: sem precisão não pode ter coordenadas", c.name)
		}
	}
	full := Locate("id", false, []byte(cases[0].raw))
	if *full.RadiusM != 12 || *full.AddressCount != 48 || full.CensusSector != "330455705" || full.MatchedAddress != "RUA ITAPUCA, 120" {
		t.Errorf("localização completa = %+v", full)
	}
}
