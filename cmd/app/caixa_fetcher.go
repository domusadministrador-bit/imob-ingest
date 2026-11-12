package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"imob/internal/caixa"
	caixahttp "imob/internal/caixa/http"
	"imob/internal/catalog"
	"imob/internal/probe"
)

// caixaFetcher liga a porta probe.ListFetcher ao pacote caixa. Os dois módulos não se
// conhecem; só a composição sabe dos dois.
type caixaFetcher struct {
	client    *http.Client
	baseURL   string
	userAgent string
	log       *slog.Logger
}

func (f caixaFetcher) Fetch(ctx context.Context, uf string) probe.FetchResult {
	r := caixahttp.Fetch(ctx, f.client, f.baseURL, uf, f.userAgent)
	result := probe.FetchResult{
		URL:         r.URL,
		HTTPStatus:  r.HTTPStatus,
		ContentType: r.ContentType,
		Bytes:       int64(len(r.Body)),
		Err:         r.Err,
	}
	switch r.Outcome {
	case caixa.OutcomeValid:
		result.Outcome = probe.OutcomeValid
	case caixa.OutcomeBlocked:
		result.Outcome = probe.OutcomeBlocked
	default:
		result.Outcome = probe.OutcomeFailed
	}
	f.log.Info("requisição à Caixa", "uf", uf, "resultado", result.Outcome, "http", r.HTTPStatus,
		"bytes", result.Bytes, "imoveis", r.Meta.Rows, "erro", errText(r.Err))
	return result
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// catalogFetcher liga a porta catalog.Fetcher ao pacote caixa.
type catalogFetcher struct {
	client    *http.Client
	baseURL   string
	userAgent string
}

func (f catalogFetcher) Fetch(ctx context.Context, uf string) catalog.FetchResult {
	r := caixahttp.Fetch(ctx, f.client, f.baseURL, uf, f.userAgent)
	result := catalog.FetchResult{HTTPStatus: r.HTTPStatus, Body: r.Body, Err: r.Err}
	switch r.Outcome {
	case caixa.OutcomeValid:
		listDate, err := time.Parse(time.DateOnly, r.Meta.GeneratedOn)
		if err != nil {
			result.Outcome, result.Err = catalog.OutcomeFailed, fmt.Errorf("data de geração ilegível: %w", err)
			break
		}
		result.Outcome, result.ListDate = catalog.OutcomeValid, listDate
	case caixa.OutcomeBlocked:
		result.Outcome = catalog.OutcomeBlocked
	default:
		result.Outcome = catalog.OutcomeFailed
	}
	return result
}
