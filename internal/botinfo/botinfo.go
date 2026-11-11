// Package botinfo é a identidade do robô de coleta: nome, contato e User-Agent.
//
// Coletor e probe montam o User-Agent por aqui, para que o teste de viabilidade meça
// exatamente o robô que coleta. A página /robo (adaptador http/) mostra os mesmos dados.
package botinfo

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Name e Version aparecem no User-Agent.
const (
	Name    = "ImobBot"
	Version = "0.1"
)

// Política de coleta descrita na página /robo (docs/04-dados-caixa.md, seção 2).
const (
	RequestsPerDay  = 27
	RequestInterval = 10 * time.Second
	PauseAfterBlock = 24 * time.Hour
	ListURLPattern  = "https://venda-imoveis.caixa.gov.br/listaweb/Lista_imoveis_{UF}.csv"
)

var (
	// ErrNoContact: o robô precisa se identificar com um contato.
	ErrNoContact = errors.New("informe o contato do responsável pelo robô (BOT_CONTACT)")
	// ErrBadContact: o contato vai no cabeçalho HTTP e precisa ser texto simples.
	ErrBadContact = errors.New("o contato do robô deve ter só caracteres ASCII visíveis, sem parênteses nem ponto e vírgula")
	// ErrBadInfoURL: a URL da página /robo precisa ser completa.
	ErrBadInfoURL = errors.New("a URL da página do robô deve ser http(s) e completa")
)

const maxContactLen = 200

// Bot é a identidade do robô.
type Bot struct {
	contact string
	infoURL string
}

// New valida e monta a identidade. infoURL pode ficar vazio enquanto não há domínio.
func New(contact, infoURL string) (Bot, error) {
	contact = strings.TrimSpace(contact)
	infoURL = strings.TrimSpace(infoURL)
	if contact == "" {
		return Bot{}, ErrNoContact
	}
	if !plainHeaderText(contact) {
		return Bot{}, ErrBadContact
	}
	if infoURL != "" {
		u, err := url.Parse(infoURL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || !plainHeaderText(infoURL) {
			return Bot{}, ErrBadInfoURL
		}
	}
	return Bot{contact: contact, infoURL: infoURL}, nil
}

// Contact é o e-mail ou a URL de contato do responsável.
func (b Bot) Contact() string { return b.contact }

// InfoURL é o endereço público da página /robo; vazio enquanto não há domínio.
func (b Bot) InfoURL() string { return b.infoURL }

// UserAgent devolve o cabeçalho enviado em toda requisição à Caixa.
//
// Sem URL:  ImobBot/0.1 (coleta diaria da lista publica; contato: CONTATO)
// Com URL:  ImobBot/0.1 (+URL; coleta diaria da lista publica; contato: CONTATO)
func (b Bot) UserAgent() string {
	prefix := ""
	if b.infoURL != "" {
		prefix = "+" + b.infoURL + "; "
	}
	return fmt.Sprintf("%s/%s (%scoleta diaria da lista publica; contato: %s)", Name, Version, prefix, b.contact)
}

func plainHeaderText(s string) bool {
	if len(s) > maxContactLen {
		return false
	}
	for _, r := range s {
		if r < 0x21 && r != ' ' || r > 0x7e || r == '(' || r == ')' || r == ';' {
			return false
		}
	}
	return true
}
