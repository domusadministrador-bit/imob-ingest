package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func noEnv(string) string { return "" }

func envWith(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestRunWithoutArgsShowsUsage(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(context.Background(), nil, noEnv, &bytes.Buffer{}, &stderr); code != exitUsage {
		t.Errorf("código = %d, esperado %d", code, exitUsage)
	}
	if !strings.Contains(stderr.String(), "uso: app") {
		t.Errorf("sem texto de uso: %q", stderr.String())
	}
}

func TestRunHelp(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(context.Background(), []string{"help"}, noEnv, &bytes.Buffer{}, &stderr); code != exitOK {
		t.Errorf("código = %d, esperado %d", code, exitOK)
	}
	for _, c := range commands() {
		if !strings.Contains(stderr.String(), c.name) {
			t.Errorf("o uso não lista o subcomando %q", c.name)
		}
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(context.Background(), []string{"nada"}, noEnv, &bytes.Buffer{}, &stderr); code != exitUsage {
		t.Errorf("código = %d, esperado %d", code, exitUsage)
	}
	if !strings.Contains(stderr.String(), `subcomando desconhecido: "nada"`) {
		t.Errorf("mensagem = %q", stderr.String())
	}
}

func TestCommandNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range commands() {
		if seen[c.name] {
			t.Errorf("subcomando repetido: %q", c.name)
		}
		seen[c.name] = true
	}
}
