package internal_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Regras verificadas. Estão descritas no AGENTS.md, seção 5.
const (
	// ruleRootStdlibOnly: o pacote raiz de um módulo (domínio, portas e casos de uso) só
	// importa a biblioteca padrão. Isso impede pgx, net/http, huma e river, e também
	// impede a raiz de importar os próprios adaptadores.
	ruleRootStdlibOnly = "raiz-so-stdlib"
	// ruleRootNoIO: hora, rede, disco e aleatoriedade entram por porta (regra 6).
	ruleRootNoIO = "raiz-sem-io"
	// ruleNoCrossModule: um módulo não importa outro módulo (regra 4).
	ruleNoCrossModule = "modulo-importa-modulo"
	// rulePlatformNoModule: internal/platform não importa módulo de domínio.
	rulePlatformNoModule = "platform-importa-modulo"
)

// Pacotes da biblioteca padrão que fazem entrada e saída e, por isso, não podem
// aparecer no pacote raiz de um módulo.
var forbiddenRootStdlib = map[string]bool{
	"crypto/rand":  true,
	"database/sql": true,
	"math/rand":    true,
	"math/rand/v2": true,
	"net":          true,
	"net/http":     true,
	"os":           true,
	"os/exec":      true,
}

type violation struct {
	Rule   string
	File   string // relativo à pasta internal/
	Detail string
}

func (v violation) String() string {
	return fmt.Sprintf("[%s] %s: %s", v.Rule, v.File, v.Detail)
}

// checkArchitecture percorre a pasta internal/ e devolve as violações encontradas.
// exempt lista módulos dispensados das regras da raiz (código anterior às regras).
func checkArchitecture(internalDir, modulePath string, exempt map[string]bool) ([]violation, error) {
	var found []violation
	fset := token.NewFileSet()
	internalPrefix := modulePath + "/internal/"

	err := filepath.WalkDir(internalDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != internalDir && (name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		rel, err := filepath.Rel(internalDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		parts := strings.Split(rel, "/")
		if len(parts) < 2 {
			return nil // arquivos soltos em internal/, como este teste
		}
		module := parts[0]
		isRoot := len(parts) == 2
		isTest := strings.HasSuffix(name, "_test.go")

		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		timeName := ""
		for _, spec := range file.Imports {
			imp, _ := strconv.Unquote(spec.Path.Value)
			if imp == "time" {
				timeName = "time"
				if spec.Name != nil {
					timeName = spec.Name.Name
				}
			}
			if target, ok := strings.CutPrefix(imp, internalPrefix); ok {
				other := strings.Split(target, "/")[0]
				switch {
				case module == "platform" && other != "platform":
					found = append(found, violation{rulePlatformNoModule, rel, "importa " + imp})
				case module != "platform" && other != "platform" && other != module:
					found = append(found, violation{ruleNoCrossModule, rel, "importa " + imp})
				}
			}
			if module == "platform" || !isRoot || isTest || exempt[module] {
				continue
			}
			if !isStdlib(imp, modulePath) {
				found = append(found, violation{ruleRootStdlibOnly, rel, "importa " + imp})
			} else if forbiddenRootStdlib[imp] {
				found = append(found, violation{ruleRootNoIO, rel, "importa " + imp})
			}
		}

		if module != "platform" && isRoot && !isTest && !exempt[module] && timeName != "" {
			ast.Inspect(file, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == timeName && (sel.Sel.Name == "Now" || sel.Sel.Name == "Sleep" || sel.Sel.Name == "Since") {
					pos := fset.Position(sel.Pos())
					found = append(found, violation{ruleRootNoIO, rel, fmt.Sprintf("linha %d chama time.%s; use a porta de relógio", pos.Line, sel.Sel.Name)})
				}
				return true
			})
		}
		return nil
	})

	sort.Slice(found, func(i, j int) bool { return found[i].String() < found[j].String() })
	return found, err
}

// isStdlib: na biblioteca padrão, o primeiro elemento do caminho não tem ponto.
// O módulo deste projeto ("imob") também não tem, por isso é tratado à parte.
func isStdlib(imp, modulePath string) bool {
	if imp == modulePath || strings.HasPrefix(imp, modulePath+"/") {
		return false
	}
	first, _, _ := strings.Cut(imp, "/")
	return !strings.Contains(first, ".")
}
