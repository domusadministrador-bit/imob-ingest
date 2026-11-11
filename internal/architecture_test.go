package internal_test

import (
	"path/filepath"
	"strings"
	"testing"
)

const modulePath = "imob"

// exemptModules são dispensados das regras do pacote raiz.
//
// caixa: junta domínio, download e gravação em disco num pacote só. Funciona e está
// testado; o AGENTS.md ("Código que já existe") manda separar na Etapa 1, ao criar
// internal/catalog. Tire daqui quando isso acontecer.
var exemptModules = map[string]bool{
	"caixa": true,
}

func TestArchitecture(t *testing.T) {
	found, err := checkArchitecture(".", modulePath, exemptModules)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range found {
		t.Errorf("violação da arquitetura: %s", v)
	}
}

// Garante que o verificador percorre o código real e que cada exceção ainda é necessária.
// Quando este teste falhar para um módulo, tire-o de exemptModules.
func TestArchitectureExemptionsAreStillNeeded(t *testing.T) {
	found, err := checkArchitecture(".", modulePath, nil)
	if err != nil {
		t.Fatal(err)
	}
	flagged := map[string]bool{}
	for _, v := range found {
		flagged[firstDir(v.File)] = true
	}
	for module := range exemptModules {
		if !flagged[module] {
			t.Errorf("o módulo %q não viola mais as regras: tire-o de exemptModules", module)
		}
	}
}

func firstDir(rel string) string {
	dir, _, _ := strings.Cut(rel, "/")
	return dir
}

// O verificador precisa acusar cada violação plantada de propósito em testdata/.
func TestArchitectureCheckerCatchesViolations(t *testing.T) {
	found, err := checkArchitecture(filepath.Join("testdata", "arch", "bad"), modulePath, map[string]bool{"legacy": true})
	if err != nil {
		t.Fatal(err)
	}
	want := []violation{
		{ruleRootStdlibOnly, "a/service.go", "importa github.com/jackc/pgx/v5"},
		{ruleRootNoIO, "b/domain.go", "importa net/http"},
		{ruleRootStdlibOnly, "c/domain.go", "importa imob/internal/c/postgres"},
		{ruleNoCrossModule, "d/http/handler.go", "importa imob/internal/a"},
		{ruleNoCrossModule, "d/handler_test.go", "importa imob/internal/b"},
		{ruleRootNoIO, "e/clock.go", "linha 6 chama time.Now; use a porta de relógio"},
		{ruleRootNoIO, "f/sleep.go", "linha 6 chama time.Sleep; use a porta de relógio"},
		{rulePlatformNoModule, "platform/x/x.go", "importa imob/internal/a"},
	}

	got := map[violation]bool{}
	for _, v := range found {
		got[v] = true
	}
	for _, w := range want {
		if !got[w] {
			t.Errorf("violação não acusada: %s", w)
		}
		delete(got, w)
	}
	for v := range got {
		t.Errorf("violação inesperada: %s", v)
	}
}

func TestArchitectureCheckerAcceptsCleanTree(t *testing.T) {
	found, err := checkArchitecture(filepath.Join("testdata", "arch", "ok"), modulePath, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range found {
		t.Errorf("falso positivo: %s", v)
	}
}
