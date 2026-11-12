package catalog

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
)

var rjFile = SourceFile{SHA256: "abc", UF: "RJ", Path: "RJ/2026-11-07_Lista_imoveis_RJ_abc.csv"}

type applyMocks struct {
	raw  *MockRawStore
	repo *MockRepository
	tx   *MockUFTx
	svc  *Service
}

// newApplyMocks prepara o arquivo com os imóveis dados e a transação da UF.
func newApplyMocks(t *testing.T, generatedOn string, rows ...string) applyMocks {
	m := applyMocks{raw: NewMockRawStore(t), repo: NewMockRepository(t), tx: NewMockUFTx(t)}
	m.raw.EXPECT().Read(mock.Anything, rjFile.Path).Return(listFile(t, generatedOn, header, rows...), nil).Once()
	m.repo.EXPECT().WithUF(mock.Anything, "RJ", mock.Anything).RunAndReturn(
		func(ctx context.Context, uf string, fn func(UFTx) error) error { return fn(m.tx) }).Once()
	m.svc = NewService(m.raw, m.repo)
	return m
}

func (m applyMocks) expectState(last *AppliedFile, inUF []Listing) {
	if last == nil {
		m.tx.EXPECT().LastApplied(mock.Anything).Return(AppliedFile{}, false, nil).Once()
	} else {
		m.tx.EXPECT().LastApplied(mock.Anything).Return(*last, true, nil).Once()
	}
	m.tx.EXPECT().ListingsInUF(mock.Anything).Return(inUF, nil).Once()
	m.tx.EXPECT().ListingsByCaixaID(mock.Anything, mock.Anything).Return(nil, nil).Once()
	m.tx.EXPECT().Cities(mock.Anything).Return([]City{{3300209, "RJ", "Araruama"}}, nil).Once()
}

func TestApplyFileInitialLoad(t *testing.T) {
	m := newApplyMocks(t, "06/11/2026", row("1", nil), row("2", nil))
	m.expectState(nil, nil)
	m.tx.EXPECT().Save(mock.Anything, mock.MatchedBy(func(f FileInfo) bool { return f.Initial && f.ListDate.Equal(day(6)) }),
		mock.MatchedBy(func(ch Changes) bool { return len(ch.New) == 2 && len(ch.Events) == 0 })).Return(nil).Once()
	m.tx.EXPECT().MarkApplied(mock.Anything, "abc", 2).Return(nil).Once()

	res, err := m.svc.ApplyFile(context.Background(), rjFile)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Applied || !res.Initial || res.New != 2 || res.Rows != 2 {
		t.Errorf("resultado = %+v", res)
	}
}

// Arquivo da mesma data ou mais antigo que o último aplicado não muda nada.
func TestApplyFileSkipsSameOrOlderDate(t *testing.T) {
	for _, generatedOn := range []string{"07/11/2026", "05/11/2026"} {
		m := newApplyMocks(t, generatedOn, row("1", nil))
		m.tx.EXPECT().LastApplied(mock.Anything).Return(AppliedFile{ListDate: day(7), Rows: 1}, true, nil).Once()
		// Sem expectativa de Save nem de MarkApplied: chamar qualquer um faz o teste falhar.

		res, err := m.svc.ApplyFile(context.Background(), rjFile)
		if err != nil {
			t.Fatal(err)
		}
		if res.Applied || res.Skipped == "" {
			t.Errorf("lista de %s: resultado = %+v", generatedOn, res)
		}
	}
}

func TestApplyFileTruncated(t *testing.T) {
	m := newApplyMocks(t, "08/11/2026", row("1", nil))
	inUF := []Listing{listing(item("1", 100), StatusActive, 6, false), listing(item("2", 100), StatusActive, 6, false),
		listing(item("3", 100), StatusActive, 6, false)}
	m.expectState(&AppliedFile{ListDate: day(7), Rows: 3}, inUF)
	m.tx.EXPECT().Save(mock.Anything, mock.Anything, mock.MatchedBy(func(ch Changes) bool { return ch.Truncated })).Return(nil).Once()
	m.tx.EXPECT().MarkApplied(mock.Anything, "abc", 1).Return(nil).Once()

	res, err := m.svc.ApplyFile(context.Background(), rjFile)
	if err != nil || !res.Truncated || res.Initial {
		t.Errorf("resultado = %+v, erro %v", res, err)
	}
}

// Só os números que não estão entre os imóveis da UF são procurados no resto do banco.
func TestApplyFileLooksUpOnlyUnknownIDs(t *testing.T) {
	m := newApplyMocks(t, "08/11/2026", row("1", nil), row("7", nil))
	m.tx.EXPECT().LastApplied(mock.Anything).Return(AppliedFile{ListDate: day(7), Rows: 1}, true, nil).Once()
	m.tx.EXPECT().ListingsInUF(mock.Anything).Return([]Listing{listing(item("1", 100), StatusActive, 6, false)}, nil).Once()
	m.tx.EXPECT().ListingsByCaixaID(mock.Anything, []string{"7"}).Return(nil, nil).Once()
	m.tx.EXPECT().Cities(mock.Anything).Return(nil, nil).Once()
	m.tx.EXPECT().Save(mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()
	m.tx.EXPECT().MarkApplied(mock.Anything, "abc", 2).Return(nil).Once()

	if _, err := m.svc.ApplyFile(context.Background(), rjFile); err != nil {
		t.Fatal(err)
	}
}

func TestApplyFileErrors(t *testing.T) {
	boom := errors.New("disco")
	raw := NewMockRawStore(t)
	raw.EXPECT().Read(mock.Anything, mock.Anything).Return(nil, boom).Once()
	if _, err := NewService(raw, NewMockRepository(t)).ApplyFile(context.Background(), rjFile); !errors.Is(err, boom) {
		t.Errorf("erro de leitura = %v", err)
	}

	raw = NewMockRawStore(t)
	raw.EXPECT().Read(mock.Anything, mock.Anything).Return([]byte("<html>"), nil).Once()
	if _, err := NewService(raw, NewMockRepository(t)).ApplyFile(context.Background(), rjFile); !errors.Is(err, ErrNotAList) {
		t.Errorf("arquivo que não é lista = %v", err)
	}

	m := newApplyMocks(t, "08/11/2026", row("1", nil))
	m.expectState(&AppliedFile{ListDate: day(7), Rows: 1}, nil)
	m.tx.EXPECT().Save(mock.Anything, mock.Anything, mock.Anything).Return(boom).Once()
	if _, err := m.svc.ApplyFile(context.Background(), rjFile); !errors.Is(err, boom) {
		t.Errorf("erro ao gravar = %v", err)
	}
}

// O importador registra e aplica em ordem de coleta e para no primeiro erro.
func TestImportStopsOnFirstError(t *testing.T) {
	raw, repo := NewMockRawStore(t), NewMockRepository(t)
	older := SourceFile{SHA256: "a", UF: "RJ", ListDate: day(6), Path: "RJ/a.csv"}
	newer := SourceFile{SHA256: "b", UF: "RJ", ListDate: day(7), Path: "RJ/b.csv"}
	raw.EXPECT().List(mock.Anything).Return([]SourceFile{newer, older}, nil).Once()

	var registered []string
	repo.EXPECT().RegisterSourceFile(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, f SourceFile) error {
		registered = append(registered, f.SHA256)
		return nil
	}).Once()
	boom := errors.New("disco")
	raw.EXPECT().Read(mock.Anything, "RJ/a.csv").Return(nil, boom).Once()

	results, err := NewService(raw, repo).Import(context.Background())
	if !errors.Is(err, boom) || len(results) != 0 {
		t.Errorf("resultado %v, erro %v", results, err)
	}
	if len(registered) != 1 || registered[0] != "a" {
		t.Errorf("registrados = %v; o mais antigo vem primeiro e o importador para no erro", registered)
	}
}

func TestAdminOverview(t *testing.T) {
	r := NewMockOverviewReader(t)
	r.EXPECT().LastRuns(mock.Anything).Return(map[string]Run{"RJ": {Status: RunOK}, "SP": {Status: RunFailed, Error: "HTTP 502"}}, nil).Once()
	r.EXPECT().LastAppliedFiles(mock.Anything).Return(map[string][]AppliedFile{
		"RJ": {{ListDate: day(12), Rows: 100}, {ListDate: day(11), Rows: 300}}, "SP": {{ListDate: day(12), Rows: 10}}}, nil).Once()
	r.EXPECT().ListingCounts(mock.Anything).Return(map[string]ListingCount{"RJ": {Active: 90, Missing: 10}}, nil).Once()
	r.EXPECT().SaleModeCounts(mock.Anything).Return(nil, nil).Once()
	r.EXPECT().UnknownSaleModes(mock.Anything).Return(nil, nil).Once()
	a := NewAdmin(r, []string{"AC", "RJ", "SP"})

	ov, err := a.Overview(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ov.UFs) != 3 || ov.UFs[0].UF != "AC" || ov.UFs[0].LastRun != "" || ov.UFs[0].ListDate != nil {
		t.Fatalf("UFs = %+v", ov.UFs)
	}
	rj, sp := ov.UFs[1], ov.UFs[2]
	if !rj.Truncated || rj.Rows != 100 || rj.Active != 90 || rj.Missing != 10 {
		t.Errorf("RJ = %+v; 100 contra 300 do arquivo anterior é truncado", rj)
	}
	if sp.Truncated || sp.LastError != "HTTP 502" {
		t.Errorf("SP = %+v; com um arquivo só não há comparação", sp)
	}
	if !a.ValidUF("RJ") || a.ValidUF("XX") {
		t.Error("ValidUF")
	}
}
