// Package config lê a configuração do processo a partir de variáveis de ambiente.
//
// É a única fonte de configuração (AGENTS.md, seção 4). Toda variável lida aqui precisa
// estar no .env.example da raiz; um teste confere.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Ambientes aceitos em APP_ENV.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

// DefaultDatabaseURL aponta para o banco do docker compose, publicado no computador local.
const DefaultDatabaseURL = "postgres://imob:imob@localhost:54320/imob?sslmode=disable"

// Config reúne a configuração de todos os subcomandos.
type Config struct {
	Env      string
	LogLevel slog.Level

	HTTPAddr    string
	DatabaseURL string

	// BotContact é o e-mail ou a URL de contato do responsável pelo robô.
	// Vai no User-Agent e na página /robo. Obrigatório para o probe.
	BotContact string
	// BotInfoURL é o endereço público da página /robo. Vazio enquanto não há domínio.
	BotInfoURL string

	// ProbeSourceIP é o IP de origem do servidor candidato, informado pelo operador.
	ProbeSourceIP string

	// HeartbeatEvery é o intervalo do sinal de vida do worker (tarefa heartbeat).
	HeartbeatEvery time.Duration

	// DataDir é a pasta dos arquivos brutos da lista (dados/bruto). Nunca é apagada.
	DataDir string

	// CollectEnabled liga a coleta diária no worker. Desligada por padrão: só o servidor
	// escolhido no teste de viabilidade liga.
	CollectEnabled bool
	// CollectHour e CollectMinute são a hora da coleta diária, no horário de Brasília.
	CollectHour, CollectMinute int

	// AdminPassword protege /admin. Vazia, o admin não existe.
	AdminPassword string

	// APIToken é o token de serviço que o app manda para ler a API de dados. Vazio, a API
	// fica aberta: só permitido fora de produção.
	APIToken string

	// SMTP para os avisos à equipe. Sem SMTPAddr ou sem AlertEmailTo, os avisos vão só
	// para o log.
	SMTPAddr     string
	SMTPUser     string
	SMTPPassword string
	MailFrom     string
	AlertEmailTo []string
}

// Load lê e valida a configuração. getenv costuma ser os.Getenv; nos testes, um mapa.
func Load(getenv func(string) string) (Config, error) {
	r := &reader{getenv: getenv}

	cfg := Config{
		Env:            r.str("APP_ENV", EnvDevelopment),
		HTTPAddr:       r.str("HTTP_ADDR", ":8080"),
		BotContact:     r.str("BOT_CONTACT", ""),
		BotInfoURL:     r.str("BOT_INFO_URL", ""),
		ProbeSourceIP:  r.str("PROBE_SOURCE_IP", ""),
		HeartbeatEvery: r.duration("WORKER_HEARTBEAT_EVERY", 5*time.Minute),
		DataDir:        r.str("DATA_DIR", "dados/bruto"),
		CollectEnabled: r.boolean("COLLECT_ENABLED", false),
	}
	cfg.CollectHour, cfg.CollectMinute = r.clock("COLLECT_AT", 4, 30)
	cfg.AdminPassword = r.str("ADMIN_PASSWORD", "")
	cfg.APIToken = r.str("API_TOKEN", "")
	cfg.SMTPAddr = r.str("SMTP_ADDR", "")
	cfg.SMTPUser = r.str("SMTP_USER", "")
	cfg.SMTPPassword = r.str("SMTP_PASSWORD", "")
	cfg.MailFrom = r.str("MAIL_FROM", "Imob <robo@imob.local>")
	cfg.AlertEmailTo = r.list("ALERT_EMAIL_TO")
	cfg.LogLevel = r.level("LOG_LEVEL", slog.LevelInfo)
	rawDatabaseURL := r.str("DATABASE_URL", "")
	cfg.DatabaseURL = rawDatabaseURL
	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = DefaultDatabaseURL
	}

	if cfg.Env != EnvDevelopment && cfg.Env != EnvProduction {
		r.fail("APP_ENV deve ser %q ou %q, veio %q", EnvDevelopment, EnvProduction, cfg.Env)
	}
	if _, err := url.Parse(cfg.DatabaseURL); err != nil {
		r.fail("DATABASE_URL inválida: %v", err)
	}
	if cfg.BotInfoURL != "" {
		if u, err := url.Parse(cfg.BotInfoURL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			r.fail("BOT_INFO_URL deve ser uma URL http(s) completa, veio %q", cfg.BotInfoURL)
		}
	}
	if cfg.ProbeSourceIP != "" {
		if _, err := netip.ParseAddr(cfg.ProbeSourceIP); err != nil {
			r.fail("PROBE_SOURCE_IP deve ser um endereço IP, veio %q", cfg.ProbeSourceIP)
		}
	}
	if cfg.HeartbeatEvery < time.Minute {
		r.fail("WORKER_HEARTBEAT_EVERY não pode ser menor que 1m")
	}
	if cfg.CollectEnabled && cfg.BotContact == "" {
		r.fail("COLLECT_ENABLED exige BOT_CONTACT: o robô precisa se identificar")
	}
	if cfg.Env == EnvProduction {
		if rawDatabaseURL == "" {
			r.fail("DATABASE_URL é obrigatória em produção")
		}
		if cfg.BotContact == "" {
			r.fail("BOT_CONTACT é obrigatório em produção: o robô precisa se identificar")
		}
		if len(cfg.APIToken) < 32 {
			r.fail("API_TOKEN é obrigatório em produção, com pelo menos 32 caracteres (openssl rand -hex 32)")
		}
	}
	return cfg, r.err()
}

// Names devolve, em ordem, o nome de toda variável que Load lê.
func Names() []string {
	seen := map[string]bool{}
	_, _ = Load(func(name string) string {
		seen[name] = true
		return ""
	})
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

type reader struct {
	getenv func(string) string
	errs   []error
}

func (r *reader) str(name, def string) string {
	if v := strings.TrimSpace(r.getenv(name)); v != "" {
		return v
	}
	return def
}

func (r *reader) duration(name string, def time.Duration) time.Duration {
	raw := r.str(name, "")
	if raw == "" {
		return def
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		r.fail("%s inválida (%q): use o formato 30s, 5m, 1h", name, raw)
		return def
	}
	return d
}

// list lê uma lista separada por vírgulas.
func (r *reader) list(name string) []string {
	var out []string
	for _, v := range strings.Split(r.str(name, ""), ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func (r *reader) boolean(name string, def bool) bool {
	raw := r.str(name, "")
	if raw == "" {
		return def
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		r.fail("%s deve ser true ou false, veio %q", name, raw)
		return def
	}
	return v
}

// clock lê uma hora no formato HH:MM.
func (r *reader) clock(name string, defHour, defMinute int) (int, int) {
	raw := r.str(name, "")
	if raw == "" {
		return defHour, defMinute
	}
	t, err := time.Parse("15:04", raw)
	if err != nil {
		r.fail("%s deve estar no formato HH:MM, veio %q", name, raw)
		return defHour, defMinute
	}
	return t.Hour(), t.Minute()
}

func (r *reader) level(name string, def slog.Level) slog.Level {
	raw := r.str(name, "")
	if raw == "" {
		return def
	}
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(raw)); err != nil {
		r.fail("%s deve ser debug, info, warn ou error, veio %q", name, raw)
		return def
	}
	return lvl
}

func (r *reader) fail(format string, args ...any) {
	r.errs = append(r.errs, fmt.Errorf(format, args...))
}

func (r *reader) err() error {
	return errors.Join(r.errs...)
}
