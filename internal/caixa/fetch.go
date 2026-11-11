package caixa

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Outcome classifica a resposta de uma requisição da lista.
type Outcome string

const (
	OutcomeValid   Outcome = "valid"   // HTTP 200 com uma lista aceita pela validação
	OutcomeBlocked Outcome = "blocked" // sinal de bloqueio: quem chama tem de parar tudo
	OutcomeFailed  Outcome = "failed"  // erro de rede, HTTP ou conteúdo inválido
)

// Response é o resultado de uma única requisição da lista de uma UF, já classificado.
type Response struct {
	URL         string
	HTTPStatus  int // zero quando não houve resposta
	ContentType string
	Body        []byte
	Outcome     Outcome
	Meta        Meta  // preenchido quando Outcome é OutcomeValid
	Err         error // motivo, quando Outcome não é OutcomeValid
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
// são de quem chama. Coletor e probe passam por aqui, então a decisão "isto é
// bloqueio" fica num lugar só.
func Fetch(ctx context.Context, client *http.Client, baseURL, uf, userAgent string) Response {
	resp := Response{URL: ListURL(baseURL, uf), Outcome: OutcomeFailed}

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

	if LooksBlocked(httpResp.StatusCode, httpResp.Header.Get("Location"), resp.Body) {
		resp.Outcome = OutcomeBlocked
		resp.Err = ErrBlocked
		return resp
	}
	if httpResp.StatusCode != http.StatusOK {
		resp.Err = fmt.Errorf("HTTP %d", httpResp.StatusCode)
		return resp
	}

	meta, err := Validate(resp.Body)
	if err != nil {
		resp.Err = err
		return resp
	}
	resp.Outcome = OutcomeValid
	resp.Meta = meta
	return resp
}
