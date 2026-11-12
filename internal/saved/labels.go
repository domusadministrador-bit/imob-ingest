package saved

import (
	"strings"
	"unicode"
)

// Nomes de cidade e bairro para a tela. Mesmas regras de search.TitleCase e
// search.DisplayCity; repetidas porque um módulo não importa outro.

var lowerWords = map[string]bool{"DE": true, "DA": true, "DO": true, "DAS": true, "DOS": true, "E": true, "D": true}

// TitleCase deixa um nome da lista ("CAMPO GRANDE DO SUL") com cara de nome
// ("Campo Grande do Sul").
func TitleCase(s string) string {
	words := strings.Fields(strings.ToUpper(s))
	for i, w := range words {
		if i > 0 && lowerWords[w] {
			words[i] = strings.ToLower(w)
			continue
		}
		r := []rune(strings.ToLower(w))
		for j, c := range r {
			if unicode.IsLetter(c) {
				r[j] = unicode.ToUpper(c)
				break
			}
		}
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

// DisplayCity usa o nome do IBGE, com acento, quando ele é o mesmo da lista.
func DisplayCity(city, ibgeName string) string {
	if ibgeName != "" && fold(ibgeName) == fold(city) {
		return ibgeName
	}
	return TitleCase(city)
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

func fold(s string) string {
	return strings.Join(strings.Fields(accents.Replace(strings.ToUpper(s))), " ")
}
