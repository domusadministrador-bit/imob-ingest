// Package geo localiza os imóveis: separa o endereço da lista em partes, monta a chave do
// prédio e traduz o resultado do geocodebr (docs/04-dados-caixa.md, seção 6.1).
package geo

import (
	"regexp"
	"strconv"
	"strings"
)

// Address é o endereço da lista separado em partes.
type Address struct {
	Street     string // logradouro normalizado: maiúsculas, sem acento, abreviações expandidas
	Number     string // número como veio ("106", "32B", "3-25"); vazio quando não há
	NumberInt  *int   // número para o geocodebr: só quando é número simples (com ou sem letra)
	Complement string // o resto: apartamento, bloco, lote, quadra...
}

// HasNumber informa se o endereço tem número de porta.
func (a Address) HasNumber() bool { return a.Number != "" }

var (
	// Parte do número: "N. 106", "Nº 36", "N 12".
	reNumberPart = regexp.MustCompile(`^N(?:[º°.]|\s)\s*(.*)$`)
	// Sem número: SN, S/N, S/Nº, S/N.º, S.N., .SN, 0SN, ".", "-", NA, 0.
	reNoNumber  = regexp.MustCompile(`^(?:0?\.?S\s*[/.]?\s*N\.?[º°.]?|SEM NUMERO|NA|[.\-]*|0+)$`)
	reSimpleNum = regexp.MustCompile(`^0*(\d+)\s*-?\s*([A-Z]?)$`)
	reParens    = regexp.MustCompile(`\([^)]*\)`)
)

// Abreviações do começo do logradouro (seção 6.1 do doc 04).
// AL e PR ficam de fora: também são siglas de rodovias estaduais ("AL-101", "PR-445").
var streetPrefixes = map[string]string{
	"R": "RUA", "AV": "AVENIDA", "AVN": "AVENIDA", "EST": "ESTRADA", "ESTR": "ESTRADA",
	"TV": "TRAVESSA", "TRAV": "TRAVESSA", "ROD": "RODOVIA",
	"PC": "PRACA", "PCA": "PRACA", "QD": "QUADRA", "LG": "LARGO",
	"VL": "VILA", "CJ": "CONJUNTO", "LOT": "LOTEAMENTO",
}

// ParseAddress separa o endereço da lista. O formato comum é
// "LOGRADOURO, N. NÚMERO, complementos".
func ParseAddress(raw string) Address {
	parts := strings.Split(raw, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	a := Address{Street: NormalizeStreet(parts[0])}
	rest := parts[1:]
	for i, p := range rest {
		m := reNumberPart.FindStringSubmatch(strings.ToUpper(p))
		if m == nil {
			continue
		}
		var extra string
		a.Number, a.NumberInt, extra = parseNumber(m[1])
		rest = append(rest[:i:i], rest[i+1:]...)
		if extra != "" {
			rest = append([]string{extra}, rest...)
		}
		break
	}
	var complement []string
	for _, p := range rest {
		if p != "" {
			complement = append(complement, p)
		}
	}
	a.Complement = strings.Join(complement, ", ")
	return a
}

// parseNumber lê o que vem depois de "N.". Devolve o número, o número para o geocodebr e,
// quando o campo traz lote ou chácara no lugar do número ("LT 11", "CH 14"), esse texto
// para ir ao complemento.
func parseNumber(raw string) (number string, n *int, complement string) {
	v := strings.Join(strings.Fields(strings.ToUpper(raw)), " ")
	if reNoNumber.MatchString(v) {
		return "", nil, ""
	}
	if m := reSimpleNum.FindStringSubmatch(v); m != nil {
		if i, err := strconv.Atoi(m[1]); err == nil {
			return m[1] + m[2], &i, ""
		}
	}
	if v[0] >= 'A' && v[0] <= 'Z' {
		return "", nil, v // lote, chácara, gleba: não é número de porta
	}
	return v, nil, "" // "3-25", "415/445": guardado como veio, sem número para o geocodebr
}

// NormalizeStreet deixa o logradouro comparável: maiúsculas, sem acento, sem o texto entre
// parênteses e com a abreviação do começo expandida ("R. REX" vira "RUA REX").
func NormalizeStreet(s string) string {
	s = Fold(reParens.ReplaceAllString(s, " "))
	words := strings.Fields(strings.ReplaceAll(s, ".", ". "))
	if len(words) == 0 {
		return ""
	}
	if full, ok := streetPrefixes[strings.TrimSuffix(words[0], ".")]; ok {
		words[0] = full
	}
	for i, w := range words {
		words[i] = strings.TrimSuffix(w, ".")
	}
	return strings.Join(strings.Fields(strings.Join(words, " ")), " ")
}

// CleanLocality tira o texto entre parênteses de bairro ou cidade:
// "BANANEIRAS (IGUABINHA)" vira "BANANEIRAS".
func CleanLocality(s string) string {
	return Fold(reParens.ReplaceAllString(s, " "))
}

// BuildingKey é a chave do prédio: município + logradouro normalizado + número
// (docs/05-ficha.md, seção 3.4). Sem número ou sem município, não há chave.
func BuildingKey(cityIBGE *int32, a Address) string {
	if cityIBGE == nil || !a.HasNumber() || a.Street == "" {
		return ""
	}
	return strconv.Itoa(int(*cityIBGE)) + "|" + a.Street + "|" + a.Number
}
