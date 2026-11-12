package catalog

import "strings"

// cp1252High traduz os bytes 0x80–0x9F do Windows-1252. Os demais bytes acima de 0x7F
// coincidem com o Latin-1: o byte é o próprio código Unicode. As cinco posições sem
// caractere definido viram U+FFFD (caractere de substituição), como no golang.org/x/text.
var cp1252High = [32]rune{
	0x20AC, 0xFFFD, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0xFFFD, 0x017D, 0xFFFD,
	0xFFFD, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0xFFFD, 0x017E, 0x0178,
}

// decodeWindows1252 converte o arquivo da Caixa (Windows-1252) para texto UTF-8.
func decodeWindows1252(b []byte) string {
	var sb strings.Builder
	sb.Grow(len(b) + len(b)/8)
	for _, c := range b {
		switch {
		case c < 0x80:
			sb.WriteByte(c)
		case c < 0xA0:
			sb.WriteRune(cp1252High[c-0x80])
		default:
			sb.WriteRune(rune(c))
		}
	}
	return sb.String()
}

var accents = strings.NewReplacer(
	"Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A",
	"É", "E", "È", "E", "Ê", "E", "Ë", "E",
	"Í", "I", "Ì", "I", "Î", "I", "Ï", "I",
	"Ó", "O", "Ò", "O", "Ô", "O", "Õ", "O", "Ö", "O",
	"Ú", "U", "Ù", "U", "Û", "U", "Ü", "U",
	"Ç", "C", "Ñ", "N",
	"'", " ", "’", " ", "`", " ", "-", " ",
)

// Fold deixa um nome comparável: maiúsculas, sem acento, sem apóstrofo nem hífen, com
// um espaço só entre as palavras. "Alta Floresta D'Oeste" e "ALTA FLORESTA D OESTE"
// ficam iguais.
func Fold(s string) string {
	return strings.Join(strings.Fields(accents.Replace(strings.ToUpper(s))), " ")
}
