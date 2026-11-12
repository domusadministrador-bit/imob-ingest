package saved

import "testing"

func TestLabels(t *testing.T) {
	if got := TitleCase("BANANEIRAS (IGUABINHA)"); got != "Bananeiras (Iguabinha)" {
		t.Errorf("TitleCase = %q", got)
	}
	if got := TitleCase("CAMPO GRANDE DO SUL"); got != "Campo Grande do Sul" {
		t.Errorf("TitleCase = %q", got)
	}
	if got := DisplayCity("SAO JOSE", "São José"); got != "São José" {
		t.Errorf("DisplayCity = %q", got)
	}
	if got := DisplayCity("SAMAMBAIA", "Brasília"); got != "Samambaia" {
		t.Errorf("DisplayCity no DF = %q", got)
	}
}
