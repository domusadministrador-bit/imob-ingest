// Package caixahttp faz a requisição da lista de uma UF à Caixa.
//
// Só a parte de rede: a decisão sobre a resposta é caixa.Classify.
package caixahttp

import (
	"context"
	"io"
	"net/http"
	"time"

	"imob/internal/caixa"
)

const maxBodyBytes = 64 << 20 // a maior lista (RJ) tem poucos MB; 64 MB é folga

// Response é o resultado de uma única requisição da lista de uma UF, já classificado.
type Response struct {
	URL         string
	HTTPStatus  int // zero quando não houve resposta
	ContentType string
	Body        []byte
	Outcome     caixa.Outcome
	Meta        caixa.Meta // preenchido quando Outcome é caixa.OutcomeValid
	Err         error      // motivo, quando Outcome não é caixa.OutcomeValid
}

// NewHTTPClient devolve o cliente da coleta. Não segue redirecionamentos: um
// redirecionamento é sinal de bloqueio.
func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout:       90 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Fetch faz uma única requisição da lista de uma UF e classifica a resposta.
//
// Nunca repete a requisição: a política de nova tentativa e a parada diante de bloqueio
// são de quem chama.
func Fetch(ctx context.Context, client *http.Client, baseURL, uf, userAgent string) Response {
	resp := Response{URL: caixa.ListURL(baseURL, uf), Outcome: caixa.OutcomeFailed}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, resp.URL, nil)
	if err != nil {
		resp.Err = err
		return resp
	}
	req.Header.Set("User-Agent", userAgent)

	httpResp, err := client.Do(req)
	if err != nil {
		resp.Err = err
		return resp
	}
	defer httpResp.Body.Close()
	resp.HTTPStatus = httpResp.StatusCode
	resp.ContentType = httpResp.Header.Get("Content-Type")

	resp.Body, err = io.ReadAll(io.LimitReader(httpResp.Body, maxBodyBytes))
	if err != nil {
		resp.Err = err
		return resp
	}
	resp.Outcome, resp.Meta, resp.Err = caixa.Classify(httpResp.StatusCode, httpResp.Header.Get("Location"), resp.Body)
	return resp
}
