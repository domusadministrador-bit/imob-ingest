package config

import (
	"bufio"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != EnvDevelopment || cfg.HTTPAddr != ":8080" || cfg.DatabaseURL != DefaultDatabaseURL {
		t.Errorf("padrões inesperados: %+v", cfg)
	}
	if cfg.LogLevel != slog.LevelInfo || cfg.HeartbeatEvery != 5*time.Minute || cfg.DataDir != "dados/bruto" ||
		cfg.CollectEnabled || cfg.CollectHour != 4 || cfg.CollectMinute != 30 {
		t.Errorf("padrões inesperados: %+v", cfg)
	}
}

func TestLoadReadsValues(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"APP_ENV":                "production",
		"LOG_LEVEL":              "debug",
		"HTTP_ADDR":              ":9000",
		"DATABASE_URL":           "postgres://u:p@db:5432/x",
		"BOT_CONTACT":            " equipe@exemplo.com ",
		"BOT_INFO_URL":           "https://exemplo.com/robo",
		"PROBE_SOURCE_IP":        "203.0.113.7",
		"WORKER_HEARTBEAT_EVERY": "2m",
		"DATA_DIR":               "/dados/bruto",
		"COLLECT_ENABLED":        "true",
		"COLLECT_AT":             "05:15",
		"SMTP_ADDR":              "smtp.exemplo.com:587",
		"SMTP_USER":              "robo",
		"SMTP_PASSWORD":          "segredo",
		"MAIL_FROM":              "Robo <robo@exemplo.com>",
		"ALERT_EMAIL_TO":         " a@exemplo.com, b@exemplo.com ,",
		"ADMIN_PASSWORD":         "senha-do-admin",
		"API_TOKEN":              "0123456789abcdef0123456789abcdef",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Env:            EnvProduction,
		LogLevel:       slog.LevelDebug,
		HTTPAddr:       ":9000",
		DatabaseURL:    "postgres://u:p@db:5432/x",
		BotContact:     "equipe@exemplo.com",
		BotInfoURL:     "https://exemplo.com/robo",
		ProbeSourceIP:  "203.0.113.7",
		HeartbeatEvery: 2 * time.Minute,
		DataDir:        "/dados/bruto",
		CollectEnabled: true,
		CollectHour:    5,
		CollectMinute:  15,
	}
	want.SMTPAddr, want.SMTPUser, want.SMTPPassword, want.MailFrom = "smtp.exemplo.com:587", "robo", "segredo", "Robo <robo@exemplo.com>"
	want.AlertEmailTo = []string{"a@exemplo.com", "b@exemplo.com"}
	want.AdminPassword = "senha-do-admin"
	want.APIToken = "0123456789abcdef0123456789abcdef"
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("Load =\n%+v\nesperado\n%+v", cfg, want)
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	cases := map[string]struct {
		vars map[string]string
		want string
	}{
		"ambiente desconhecido":      {map[string]string{"APP_ENV": "staging"}, "APP_ENV"},
		"nível de log inválido":      {map[string]string{"LOG_LEVEL": "verbose"}, "LOG_LEVEL"},
		"intervalo ilegível":         {map[string]string{"WORKER_HEARTBEAT_EVERY": "cinco"}, "WORKER_HEARTBEAT_EVERY"},
		"intervalo curto demais":     {map[string]string{"WORKER_HEARTBEAT_EVERY": "10s"}, "WORKER_HEARTBEAT_EVERY"},
		"URL do robô sem esquema":    {map[string]string{"BOT_INFO_URL": "exemplo.com/robo"}, "BOT_INFO_URL"},
		"produção sem banco":         {map[string]string{"APP_ENV": "production", "BOT_CONTACT": "x@y"}, "DATABASE_URL"},
		"produção sem contato":       {map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://db/x"}, "BOT_CONTACT"},
		"contato só com espaços":     {map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://db/x", "BOT_CONTACT": "   "}, "BOT_CONTACT"},
		"banco com URL malformada":   {map[string]string{"DATABASE_URL": "postgres://%zz"}, "DATABASE_URL"},
		"IP de origem inválido":      {map[string]string{"PROBE_SOURCE_IP": "meu-servidor"}, "PROBE_SOURCE_IP"},
		"coleta sem contato":         {map[string]string{"COLLECT_ENABLED": "true"}, "BOT_CONTACT"},
		"coleta ligada ilegível":     {map[string]string{"COLLECT_ENABLED": "talvez"}, "COLLECT_ENABLED"},
		"hora da coleta ilegível":    {map[string]string{"COLLECT_AT": "4h30"}, "COLLECT_AT"},
		"vários erros de uma só vez": {map[string]string{"APP_ENV": "x", "LOG_LEVEL": "y"}, "LOG_LEVEL"},
		"produção sem token da API":  {map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://db/x", "BOT_CONTACT": "x@y"}, "API_TOKEN"},
		"produção com token curto":   {map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://db/x", "BOT_CONTACT": "x@y", "API_TOKEN": "curto"}, "API_TOKEN"},
	}
	for name, c := range cases {
		_, err := Load(env(c.vars))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: erro = %v, esperado menção a %s", name, err, c.want)
		}
	}
}

// Variáveis do .env.example que o docker compose usa e o binário não lê.
var composeOnly = map[string]bool{
	"DB_PASSWORD":       true,
	"HOST_API_PORT":     true,
	"HOST_DB_PORT":      true,
	"HOST_MAILPIT_PORT": true,
}

// Toda variável lida está no .env.example, e toda variável do .env.example é lida
// pelo binário ou pelo compose.
func TestEnvExampleMatchesConfig(t *testing.T) {
	documented := readEnvExample(t, filepath.Join("..", "..", "..", ".env.example"))

	for _, name := range Names() {
		if !documented[name] {
			t.Errorf("%s é lida pela configuração mas não está no .env.example", name)
		}
		delete(documented, name)
	}
	var extra []string
	for name := range documented {
		if !composeOnly[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	for _, name := range extra {
		t.Errorf("%s está no .env.example mas ninguém lê", name)
	}
}

// readEnvExample aceita linhas "NOME=valor" e "# NOME=valor" (variável opcional comentada).
func readEnvExample(t *testing.T, path string) map[string]bool {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	names := map[string]bool{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		line = strings.TrimSpace(strings.TrimPrefix(line, "#"))
		name, _, ok := strings.Cut(line, "=")
		if !ok || name == "" || strings.ToUpper(name) != name || strings.ContainsAny(name, " \t") {
			continue
		}
		names[name] = true
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return names
}
