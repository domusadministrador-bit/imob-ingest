// Package caixa baixa e valida a lista pública de imóveis da Caixa, um arquivo por UF.
//
// Regras de coleta do projeto (docs/04-dados-caixa.md): um único IP, robô identificado,
// intervalo entre requisições e parada total ao primeiro sinal de bloqueio. Este pacote
// nunca tenta contornar proteção: não segue redirecionamentos, não troca cabeçalhos e
// não repete a requisição depois de um bloqueio.
package caixa

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// BaseURL é o endereço oficial da lista. O arquivo de cada UF é BaseURL + "Lista_imoveis_<UF>.csv".
const BaseURL = "https://venda-imoveis.caixa.gov.br/listaweb/"

// UFs são as 27 unidades da federação, na ordem em que são coletadas.
var UFs = []string{
	"AC", "AL", "AM", "AP", "BA", "CE", "DF", "ES", "GO", "MA", "MG", "MS", "MT", "PA",
	"PB", "PE", "PI", "PR", "RJ", "RN", "RO", "RR", "RS", "SC", "SE", "SP", "TO",
}

// ValidUF informa se a sigla é uma das 27 UFs.
func ValidUF(uf string) bool {
	for _, u := range UFs {
		if u == uf {
			return true
		}
	}
	return false
}

// ListURL devolve o endereço do arquivo de uma UF a partir de uma base.
func ListURL(base, uf string) string {
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base + "Lista_imoveis_" + uf + ".csv"
}

var (
	// ErrBlocked indica que a resposta parece vir da proteção anti-robô. A coleta deve parar.
	ErrBlocked = errors.New("resposta de bloqueio ou desafio anti-robô")
	// ErrInvalid indica que o conteúdo não é uma lista de imóveis válida.
	ErrInvalid = errors.New("arquivo não é uma lista válida")
)

// Meta descreve um arquivo de lista aceito.
type Meta struct {
	// GeneratedOn é a "Data de geração" informada pela Caixa, no formato AAAA-MM-DD.
	GeneratedOn string
	// Rows é o número de imóveis (linhas com link de acesso contendo um ID numérico).
	Rows int
}

var (
	reGenerated = regexp.MustCompile(`Data de gera[^;]*;\s*(\d{2})/(\d{2})/(\d{4})`)
	reListingID = regexp.MustCompile(`hdnimovel=(\d+)`)
)

// LooksBlocked aplica os sinais de bloqueio descritos na documentação: redirecionamento,
// HTML onde deveria vir CSV, ou menção ao serviço de proteção.
func LooksBlocked(status int, location string, body []byte) bool {
	if status >= 300 && status < 400 {
		return true
	}
	if strings.Contains(strings.ToLower(location), "perfdrive") {
		return true
	}
	head := bytes.ToLower(firstBytes(body, 4096))
	for _, marker := range []string{"perfdrive", "radware", "shieldsquare", "captcha"} {
		if bytes.Contains(head, []byte(marker)) {
			return true
		}
	}
	return false
}

// Validate confere se o conteúdo é uma lista da Caixa e devolve a data de geração e o
// número de imóveis. O conteúdo é analisado em bytes, como veio (Windows-1252): todos os
// marcadores usados aqui são ASCII, então não é preciso converter a codificação.
func Validate(body []byte) (Meta, error) {
	head := firstBytes(body, 4096)
	trimmed := bytes.TrimSpace(head)
	lower := bytes.ToLower(trimmed)
	if bytes.HasPrefix(lower, []byte("<")) || bytes.Contains(lower, []byte("<html")) {
		return Meta{}, fmt.Errorf("%w: conteúdo é HTML", ErrInvalid)
	}
	if !bytes.Contains(head, []byte("Lista de Im")) {
		return Meta{}, fmt.Errorf("%w: sem a assinatura \"Lista de Im\"", ErrInvalid)
	}
	if !bytes.Contains(head, []byte("Link de acesso")) || !bytes.Contains(head, []byte("Modalidade de venda")) {
		return Meta{}, fmt.Errorf("%w: cabeçalho sem as colunas esperadas", ErrInvalid)
	}
	m := reGenerated.FindSubmatch(head)
	if m == nil {
		return Meta{}, fmt.Errorf("%w: sem a data de geração", ErrInvalid)
	}
	rows := len(reListingID.FindAll(body, -1))
	if rows == 0 {
		return Meta{}, fmt.Errorf("%w: nenhum imóvel no arquivo", ErrInvalid)
	}
	return Meta{
		GeneratedOn: fmt.Sprintf("%s-%s-%s", m[3], m[2], m[1]),
		Rows:        rows,
	}, nil
}

func firstBytes(b []byte, n int) []byte {
	if len(b) > n {
		return b[:n]
	}
	return b
}
