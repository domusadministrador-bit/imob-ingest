package caixa

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxBodyBytes  = 64 << 20 // a maior lista (RJ) tem poucos MB; 64 MB é folga
	manifestName  = "coletas.jsonl"
	breakerName   = "bloqueado-ate.txt"
	breakerPeriod = 24 * time.Hour
)

// Status de uma tentativa de coleta de uma UF.
const (
	StatusOK        = "ok"        // arquivo novo, validado e gravado
	StatusUnchanged = "unchanged" // arquivo idêntico a um já gravado
	StatusFailed    = "failed"    // erro de rede, HTTP ou conteúdo inválido
	StatusBlocked   = "blocked"   // sinal de bloqueio: a coleta inteira para
)

// Record é uma linha do manifesto (coletas.jsonl): uma tentativa de coleta de uma UF.
type Record struct {
	At              time.Time `json:"at"`
	UF              string    `json:"uf"`
	Status          string    `json:"status"`
	HTTPStatus      int       `json:"http_status,omitempty"`
	Bytes           int       `json:"bytes,omitempty"`
	SHA256          string    `json:"sha256,omitempty"`
	ListGeneratedOn string    `json:"list_generated_on,omitempty"`
	Rows            int       `json:"rows,omitempty"`
	File            string    `json:"file,omitempty"`
	Error           string    `json:"error,omitempty"`
}

// Collector baixa a lista de cada UF, uma por vez, e guarda o arquivo bruto.
type Collector struct {
	BaseURL   string        // endereço base da lista
	UserAgent string        // identificação do robô, com contato
	Dir       string        // pasta onde ficam os arquivos e o manifesto
	Interval  time.Duration // espera entre uma UF e a próxima
	RetryWait time.Duration // espera antes da segunda (e última) tentativa de uma UF
	Client    *http.Client  // opcional; por padrão, um cliente que não segue redirecionamentos
	Now       func() time.Time
	Logf      func(format string, args ...any)
}

func (c *Collector) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Collector) logf(format string, args ...any) {
	if c.Logf != nil {
		c.Logf(format, args...)
	}
}

func (c *Collector) client() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	return &http.Client{
		Timeout: 90 * time.Second,
		// Um redirecionamento é tratado como sinal de bloqueio; por isso não é seguido.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// BlockedUntil devolve até quando a coleta está suspensa por um bloqueio anterior.
// O segundo valor é falso quando não há suspensão em vigor.
func (c *Collector) BlockedUntil() (time.Time, bool) {
	raw, err := os.ReadFile(filepath.Join(c.Dir, breakerName))
	if err != nil {
		return time.Time{}, false
	}
	until, err := time.Parse(time.RFC3339, strings.TrimSpace(string(raw)))
	if err != nil || !c.now().Before(until) {
		return time.Time{}, false
	}
	return until, true
}

// Run coleta as UFs informadas, em sequência. Ao primeiro sinal de bloqueio, grava a
// suspensão de 24 horas e devolve ErrBlocked sem tentar as UFs restantes.
func (c *Collector) Run(ctx context.Context, ufs []string) ([]Record, error) {
	if until, blocked := c.BlockedUntil(); blocked {
		return nil, fmt.Errorf("%w: coleta suspensa até %s", ErrBlocked, until.Format(time.RFC3339))
	}
	if err := os.MkdirAll(c.Dir, 0o755); err != nil {
		return nil, err
	}
	known, err := c.knownHashes()
	if err != nil {
		return nil, err
	}

	var records []Record
	for i, uf := range ufs {
		if i > 0 {
			if err := sleep(ctx, c.Interval); err != nil {
				return records, err
			}
		}
		rec := c.collectUF(ctx, uf, known)
		if rec.Status == StatusFailed && ctx.Err() == nil {
			c.logf("%s: falhou (%s); nova tentativa em %s", uf, rec.Error, c.RetryWait)
			if err := c.appendManifest(rec); err != nil {
				return records, err
			}
			records = append(records, rec)
			if err := sleep(ctx, c.RetryWait); err != nil {
				return records, err
			}
			rec = c.collectUF(ctx, uf, known)
		}
		if err := c.appendManifest(rec); err != nil {
			return records, err
		}
		records = append(records, rec)
		c.logf("%s: %s %s", uf, rec.Status, describe(rec))

		if rec.Status == StatusBlocked {
			until := c.now().Add(breakerPeriod)
			_ = os.WriteFile(filepath.Join(c.Dir, breakerName), []byte(until.Format(time.RFC3339)+"\n"), 0o644)
			return records, fmt.Errorf("%w em %s: coleta suspensa até %s", ErrBlocked, uf, until.Format(time.RFC3339))
		}
	}
	return records, nil
}

func (c *Collector) collectUF(ctx context.Context, uf string, known map[string]string) Record {
	rec := Record{At: c.now().UTC(), UF: uf, Status: StatusFailed}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ListURL(c.BaseURL, uf), nil)
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	req.Header.Set("User-Agent", c.UserAgent)

	resp, err := c.client().Do(req)
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	defer resp.Body.Close()
	rec.HTTPStatus = resp.StatusCode

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	rec.Bytes = len(body)

	if LooksBlocked(resp.StatusCode, resp.Header.Get("Location"), body) {
		rec.Status = StatusBlocked
		rec.Error = ErrBlocked.Error()
		return rec
	}
	if resp.StatusCode != http.StatusOK {
		rec.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return rec
	}

	meta, err := Validate(body)
	if err != nil {
		rec.Error = err.Error()
		return rec
	}
	sum := sha256.Sum256(body)
	rec.SHA256 = hex.EncodeToString(sum[:])
	rec.ListGeneratedOn = meta.GeneratedOn
	rec.Rows = meta.Rows

	if file, seen := known[uf+":"+rec.SHA256]; seen {
		rec.Status = StatusUnchanged
		rec.File = file
		return rec
	}

	rel := filepath.Join(uf, fmt.Sprintf("%s_Lista_imoveis_%s_%s.csv", meta.GeneratedOn, uf, rec.SHA256[:8]))
	if err := writeFileAtomic(filepath.Join(c.Dir, rel), body); err != nil {
		rec.Error = err.Error()
		return rec
	}
	known[uf+":"+rec.SHA256] = rel
	rec.Status = StatusOK
	rec.File = rel
	return rec
}

// knownHashes lê o manifesto e devolve os arquivos já gravados, por UF e hash.
func (c *Collector) knownHashes() (map[string]string, error) {
	known := map[string]string{}
	f, err := os.Open(filepath.Join(c.Dir, manifestName))
	if errors.Is(err, os.ErrNotExist) {
		return known, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		var rec Record
		if json.Unmarshal(scanner.Bytes(), &rec) != nil {
			continue // linha corrompida não impede a coleta
		}
		if rec.Status == StatusOK && rec.SHA256 != "" {
			known[rec.UF+":"+rec.SHA256] = rec.File
		}
	}
	return known, scanner.Err()
}

func (c *Collector) appendManifest(rec Record) error {
	line, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(c.Dir, manifestName), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}

// writeFileAtomic grava num arquivo temporário e renomeia, para nunca deixar um arquivo pela metade.
func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func describe(rec Record) string {
	switch rec.Status {
	case StatusOK, StatusUnchanged:
		return fmt.Sprintf("(lista de %s, %d imóveis)", rec.ListGeneratedOn, rec.Rows)
	default:
		return "(" + rec.Error + ")"
	}
}
