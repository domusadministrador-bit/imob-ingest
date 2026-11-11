package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"imob/internal/platform/db/dbtest"
)

func envWith(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestMigrateCommand(t *testing.T) {
	pool := dbtest.NewEmpty(t)
	getenv := envWith(map[string]string{"DATABASE_URL": dbtest.URL(pool)})
	ctx := context.Background()

	status := func() string {
		t.Helper()
		var out bytes.Buffer
		if code := run(ctx, []string{"migrate", "status"}, getenv, &out, &bytes.Buffer{}); code != exitOK {
			t.Fatalf("migrate status: código %d", code)
		}
		return out.String()
	}

	if s := status(); !strings.Contains(s, "00001_init.sql") || !strings.Contains(s, "pendente") {
		t.Errorf("antes do up:\n%s", s)
	}
	if code := run(ctx, []string{"migrate"}, getenv, &bytes.Buffer{}, &bytes.Buffer{}); code != exitOK {
		t.Fatalf("migrate: código %d", code)
	}
	if s := status(); strings.Contains(s, "pendente") || !strings.Contains(s, "aplicada") {
		t.Errorf("depois do up:\n%s", s)
	}
	if code := run(ctx, []string{"migrate", "down"}, getenv, &bytes.Buffer{}, &bytes.Buffer{}); code != exitOK {
		t.Fatalf("migrate down: código %d", code)
	}
	if s := status(); !strings.Contains(s, "pendente") {
		t.Errorf("depois do down:\n%s", s)
	}
}

func TestMigrateRejectsUnknownAction(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(context.Background(), []string{"migrate", "apagar"}, noEnv, &bytes.Buffer{}, &stderr); code != exitUsage {
		t.Errorf("código = %d, esperado %d", code, exitUsage)
	}
}
