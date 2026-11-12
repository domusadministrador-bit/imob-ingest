package postgres

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/encoding/charmap"

	"imob/internal/catalog"
	"imob/internal/platform/db/dbtest"
)

// memRaw é um RawStore em memória.
type memRaw map[string][]byte

func (m memRaw) Read(_ context.Context, path string) ([]byte, error) {
	b, ok := m[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return b, nil
}

type fixture struct {
	t    *testing.T
	pool *pgxpool.Pool
	raw  memRaw
	svc  *catalog.Service
	seq  int
}

func newFixture(t *testing.T) *fixture {
	pool := dbtest.New(t)
	raw := memRaw{}
	return &fixture{t: t, pool: pool, raw: raw, svc: catalog.NewService(raw, NewRepository(pool))}
}

// row: id;preço;endereço;cidade
type row struct {
	id, city, address string
	price             int
}

// apply monta o arquivo da UF na data dada, registra em source_files e aplica.
func (f *fixture) apply(uf string, day int, rows ...row) catalog.ApplyResult {
	f.t.Helper()
	f.seq++
	date := fmt.Sprintf("%02d/11/2026", day)
	var b strings.Builder
	b.WriteString("\n Lista de Imóveis da Caixa;;Data de geração:;" + date + ";;;;;;;\n")
	b.WriteString(" N° do imóvel;UF;Cidade;Bairro;Endereço;Preço;Valor de avaliação;Desconto;Financiamento;Descrição;Modalidade de venda;Link de acesso\n\n")
	for _, r := range rows {
		city := r.city
		if city == "" {
			city = "ARARUAMA"
		}
		address := r.address
		if address == "" {
			address = "RUA A, N. " + r.id
		}
		fmt.Fprintf(&b, " %s ;%s ;%s ;CENTRO ;%s ;%d,00;%d,00;50.00;Não;Casa, 0.00 de área total, 50.00 de área privativa.;Venda Direta Online;https://x/?hdnimovel=%s\n",
			r.id, uf, city, address, r.price, 2*r.price, r.id)
	}
	body, err := charmap.Windows1252.NewEncoder().Bytes([]byte(b.String()))
	if err != nil {
		f.t.Fatal(err)
	}
	sha := fmt.Sprintf("%064x", f.seq)
	path := fmt.Sprintf("%s/2026-11-%02d_Lista_imoveis_%s_%s.csv", uf, day, uf, sha[len(sha)-8:])
	f.raw[path] = body
	listDate := time.Date(2026, 11, day, 0, 0, 0, 0, time.UTC)
	if _, err := f.pool.Exec(context.Background(),
		`INSERT INTO source_files (sha256, uf, list_generated_on, path, bytes) VALUES ($1, $2, $3, $4, $5)`,
		sha, uf, listDate, path, len(body)); err != nil {
		f.t.Fatal(err)
	}
	res, err := f.svc.ApplyFile(context.Background(), catalog.SourceFile{SHA256: sha, UF: uf, ListDate: listDate, Path: path})
	if err != nil {
		f.t.Fatalf("aplicar %s de %s: %v", uf, date, err)
	}
	return res
}

func (f *fixture) events() []string {
	f.t.Helper()
	rows, err := f.pool.Query(context.Background(), `
		SELECT l.caixa_id || ':' || e.kind || ':' || to_char(e.list_generated_on, 'DD')
		FROM listing_events e JOIN listings l ON l.id = e.listing_id
		ORDER BY e.list_generated_on, l.caixa_id, e.kind`)
	if err != nil {
		f.t.Fatal(err)
	}
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			f.t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func (f *fixture) scalar(sql string, args ...any) string {
	f.t.Helper()
	var s string
	if err := f.pool.QueryRow(context.Background(), sql, args...).Scan(&s); err != nil {
		f.t.Fatalf("%s: %v", sql, err)
	}
	return s
}

// Uma semana sintética que passa por todas as regras da comparação, gravada no Postgres.
func TestApplyDaysThroughPostgres(t *testing.T) {
	f := newFixture(t)

	if res := f.apply("RJ", 6, row{id: "1", price: 100}, row{id: "2", price: 200}, row{id: "3", price: 300}); !res.Initial || res.New != 3 {
		t.Fatalf("carga inicial = %+v", res)
	}
	f.apply("RJ", 7, row{id: "1", price: 90}, row{id: "3", price: 300, address: "RUA NOVA, N. 3"}, row{id: "4", price: 400})
	f.apply("RJ", 8, row{id: "1", price: 90}, row{id: "3", price: 300, address: "RUA NOVA, N. 3"}, row{id: "4", price: 400})
	f.apply("SP", 8, row{id: "5", price: 500, city: "SAO PAULO"})
	f.apply("RJ", 9, row{id: "1", price: 90}, row{id: "2", price: 150}, row{id: "3", price: 300, address: "RUA NOVA, N. 3"},
		row{id: "4", price: 400}, row{id: "5", price: 500})

	want := []string{
		"1:price_down:07", "2:missing:07", "4:new:07",
		"2:removed:08",
		"2:price_down:09", "2:returned:09",
	}
	if got := f.events(); !slices.Equal(got, want) {
		t.Errorf("eventos:\n got %v\nwant %v", got, want)
	}

	// Imóvel que saiu e voltou: ativo, datas de ausência limpas, origem mantida.
	if got := f.scalar(`SELECT status || '|' || coalesce(missing_since::text, '-') || '|' || coalesce(removed_on::text, '-') || '|' ||
		first_seen_on::text || '|' || from_initial_load::text FROM listings WHERE caixa_id = '2'`); got != "active|-|-|2026-11-06|true" {
		t.Errorf("imóvel 2 = %s", got)
	}
	// Mudou de UF: só a UF muda, sem evento new.
	if got := f.scalar(`SELECT uf || '|' || first_seen_on::text FROM listings WHERE caixa_id = '5'`); got != "RJ|2026-11-08" {
		t.Errorf("imóvel 5 = %s", got)
	}
	if got := f.scalar(`SELECT count(*)::text FROM listing_history WHERE listing_id = (SELECT id FROM listings WHERE caixa_id = '2')`); got != "2" {
		t.Errorf("histórico do imóvel 2 = %s linhas, esperado 2 (carga e volta com outro preço)", got)
	}
	if got := f.scalar(`SELECT last_seen_on::text || '|' || address || '|' || city_ibge::text FROM listings WHERE caixa_id = '3'`); got != "2026-11-09|RUA NOVA, N. 3|3300209" {
		t.Errorf("imóvel 3 = %s", got)
	}
	if got := f.scalar(`SELECT count(*)::text FROM source_files WHERE applied_at IS NULL`); got != "0" {
		t.Errorf("%s arquivos sem applied_at", got)
	}
}

// Reaplicar o mesmo dia (ou um dia mais antigo) não cria nenhum evento a mais.
func TestReapplyDoesNotDuplicate(t *testing.T) {
	f := newFixture(t)
	f.apply("RJ", 6, row{id: "1", price: 100}, row{id: "2", price: 200})
	f.apply("RJ", 7, row{id: "1", price: 90})
	before := f.events()

	if res := f.apply("RJ", 7, row{id: "1", price: 80}); res.Applied {
		t.Errorf("arquivo da mesma data foi aplicado: %+v", res)
	}
	if res := f.apply("RJ", 6, row{id: "1", price: 100}); res.Applied {
		t.Errorf("arquivo mais antigo foi aplicado: %+v", res)
	}
	if after := f.events(); !slices.Equal(before, after) {
		t.Errorf("eventos mudaram ao reaplicar:\n antes %v\ndepois %v", before, after)
	}
}

// A carga inicial do tamanho do RJ cabe em poucos segundos.
func TestInitialLoadOfLargeUF(t *testing.T) {
	f := newFixture(t)
	rows := make([]row, 9000)
	for i := range rows {
		rows[i] = row{id: fmt.Sprint(100000 + i), price: 100000 + i}
	}
	start := time.Now()
	res := f.apply("RJ", 6, rows...)
	elapsed := time.Since(start)
	if res.New != 9000 {
		t.Fatalf("novos = %d", res.New)
	}
	start = time.Now()
	for i := range rows {
		rows[i].price -= 1000 // queda geral de preço no dia seguinte
	}
	res = f.apply("RJ", 7, rows...)
	elapsedNext := time.Since(start)
	t.Logf("9.000 imóveis: carga inicial em %s, queda geral em %s", elapsed, elapsedNext)
	if res.Events != 9000 || elapsed > 10*time.Second || elapsedNext > 10*time.Second {
		t.Errorf("eventos %d; tempos %s e %s", res.Events, elapsed, elapsedNext)
	}
}
