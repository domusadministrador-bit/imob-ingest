package geo

import "strings"

var accents = strings.NewReplacer(
	"Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A",
	"É", "E", "È", "E", "Ê", "E", "Ë", "E",
	"Í", "I", "Ì", "I", "Î", "I", "Ï", "I",
	"Ó", "O", "Ò", "O", "Ô", "O", "Õ", "O", "Ö", "O",
	"Ú", "U", "Ù", "U", "Û", "U", "Ü", "U",
	"Ç", "C", "Ñ", "N",
	"'", " ", "’", " ", "`", " ", "-", " ",
)

// Fold deixa um nome comparável: maiúsculas, sem acento, sem apóstrofo nem hífen, com um
// espaço só entre as palavras. É a mesma regra do catalog.Fold; repetida aqui porque um
// módulo não importa outro.
func Fold(s string) string {
	return strings.Join(strings.Fields(accents.Replace(strings.ToUpper(s))), " ")
}
