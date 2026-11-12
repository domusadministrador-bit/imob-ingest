package catalog

import (
	"os"
	"regexp"
	"testing"
)

// A normalização precisa cobrir todos os nomes do IBGE: depois de Fold, só ASCII e
// nenhum nome repetido na mesma UF. Os nomes vêm da própria migração.
func TestFoldCoversAllIBGENames(t *testing.T) {
	sql, err := os.ReadFile("../../db/migration/000003_cities.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`\((\d+), '([A-Z]{2})', '((?:[^']|'')+)'\)`)
	rows := re.FindAllStringSubmatch(string(sql), -1)
	if len(rows) != 5571 {
		t.Fatalf("%d municípios lidos da migração, esperado 5571", len(rows))
	}
	seen := map[string]bool{}
	for _, r := range rows {
		folded := Fold(regexp.MustCompile(`''`).ReplaceAllString(r[3], "'"))
		for i := 0; i < len(folded); i++ {
			if folded[i] > 0x7e {
				t.Errorf("%s (%s): sobrou caractere fora do ASCII em %q", r[3], r[2], folded)
				break
			}
		}
		key := r[2] + "|" + folded
		if seen[key] {
			t.Errorf("dois municípios de %s ficam iguais depois de normalizar: %q", r[2], folded)
		}
		seen[key] = true
	}
}
