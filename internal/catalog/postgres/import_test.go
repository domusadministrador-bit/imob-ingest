package postgres

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"imob/internal/catalog"
	"imob/internal/catalog/files"
	"imob/internal/platform/db/dbtest"
)

func at(day, hour int) time.Time { return time.Date(2026, 11, day, hour, 0, 0, 0, time.UTC) }

// Os mesmos arquivos, aplicados um a um (coleta ao vivo) ou importados de uma vez, dão
// exatamente o mesmo catálogo.
func TestImportEqualsLiveCollection(t *testing.T) {
	live := newFixture(t)
	live.applyFile(live.write("RJ", 6, at(6, 7), row{id: "1", price: 100}, row{id: "2", price: 200}, row{id: "3", price: 300}))
	live.applyFile(live.write("SP", 6, at(6, 8), row{id: "5", price: 500, city: "SAO PAULO"}))
	live.applyFile(live.write("RJ", 7, at(7, 7), row{id: "1", price: 90}, row{id: "3", price: 300}, row{id: "4", price: 400}))
	// Segundo arquivo do RJ com a mesma data, coletado depois: a coleta ao vivo ignora.
	if res := live.applyFile(live.write("RJ", 7, at(7, 9), row{id: "1", price: 50})); res.Applied {
		t.Fatalf("arquivo da mesma data foi aplicado: %+v", res)
	}
	live.applyFile(live.write("SP", 7, at(7, 8), row{id: "5", price: 500, city: "SAO PAULO"}))
	live.applyFile(live.write("RJ", 8, at(8, 7), row{id: "1", price: 90}, row{id: "3", price: 300}, row{id: "4", price: 400}))
	live.applyFile(live.write("SP", 8, at(8, 8), row{id: "5", price: 450, city: "SAO PAULO"}, row{id: "6", price: 600, city: "SAO PAULO"}))

	imported := dbtest.New(t)
	svc := catalog.NewService(files.New(live.dir), NewRepository(imported))
	results, err := svc.Import(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 7 {
		t.Fatalf("%d arquivos importados, esperado 7", len(results))
	}
	if got, want := dump(t, imported), dump(t, live.pool); got != want {
		t.Errorf("importar e coletar ao vivo deram estados diferentes:\n--- importado\n%s\n--- ao vivo\n%s", got, want)
	}

	// Importar de novo não muda nada.
	again, err := svc.Import(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range again {
		if r.Result.Applied {
			t.Errorf("%s aplicado de novo", r.File.Path)
		}
	}
	if got, want := dump(t, imported), dump(t, live.pool); got != want {
		t.Error("a segunda importação mudou o catálogo")
	}
}

// dump descreve o catálogo sem IDs nem horários do relógio, para comparar dois bancos.
func dump(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	queries := []string{
		`SELECT caixa_id, uf, coalesce(city_ibge::text, '-'), price_cents::text, status, first_seen_on::text, last_seen_on::text,
		        coalesce(missing_since::text, '-'), coalesce(removed_on::text, '-'), from_initial_load::text
		 FROM listings ORDER BY caixa_id`,
		`SELECT l.caixa_id, h.list_generated_on::text, h.price_cents::text, h.discount_bp::text, h.sale_mode
		 FROM listing_history h JOIN listings l ON l.id = h.listing_id ORDER BY 1, 2`,
		`SELECT l.caixa_id, e.kind, e.list_generated_on::text, e.detail::text, e.from_initial_load::text
		 FROM listing_events e JOIN listings l ON l.id = e.listing_id ORDER BY 1, 3, 2`,
		`SELECT path, (applied_at IS NOT NULL)::text, coalesce(rows::text, '-') FROM source_files ORDER BY path`,
	}
	var b strings.Builder
	for _, q := range queries {
		rows, err := pool.Query(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			values, err := rows.Values()
			if err != nil {
				t.Fatal(err)
			}
			var cols []string
			for _, v := range values {
				cols = append(cols, v.(string))
			}
			b.WriteString(strings.Join(cols, "|") + "\n")
		}
		rows.Close()
		b.WriteString("--\n")
	}
	return b.String()
}

func TestSortForImport(t *testing.T) {
	files := []catalog.SourceFile{
		{Path: "RJ/b", ListDate: at(7, 0), CollectedAt: at(7, 9)},
		{Path: "RJ/a", ListDate: at(7, 0), CollectedAt: at(7, 7)},
		{Path: "SP/z", ListDate: at(6, 0), CollectedAt: at(6, 8)},
		{Path: "RJ/c", ListDate: at(7, 0), CollectedAt: at(7, 7)},
	}
	catalog.SortForImport(files)
	var got []string
	for _, f := range files {
		got = append(got, f.Path)
	}
	if want := []string{"SP/z", "RJ/a", "RJ/c", "RJ/b"}; !slices.Equal(got, want) {
		t.Errorf("ordem = %v, esperado %v", got, want)
	}
}
