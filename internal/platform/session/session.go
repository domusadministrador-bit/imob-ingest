// Package session guarda quem está logado e em qual organização, com o scs. A sessão
// fica no Postgres (tabela sessions) e o navegador recebe só um cookie com o token.
package session

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	keyUser = "user_id"
	keyOrg  = "org_id"
	// Lifetime é quanto a sessão dura sem novo login.
	Lifetime = 30 * 24 * time.Hour
)

// Manager lê e grava a sessão.
type Manager struct {
	scs *scs.SessionManager
}

// New guarda as sessões no Postgres. secure liga o atributo Secure do cookie (HTTPS);
// só fica desligado no desenvolvimento.
func New(pool *pgxpool.Pool, secure bool) *Manager {
	return newManager(pgxstore.New(pool), secure)
}

// NewMemory guarda as sessões na memória, para testes e para o `app openapi`.
func NewMemory() *Manager {
	return newManager(memstore.New(), false)
}

func newManager(store scs.Store, secure bool) *Manager {
	m := scs.New()
	m.Store = store
	m.Lifetime = Lifetime
	m.Cookie.Name = "imob_sessao"
	m.Cookie.HttpOnly = true
	m.Cookie.SameSite = http.SameSiteLaxMode
	m.Cookie.Secure = secure
	m.Cookie.Persist = true
	return &Manager{scs: m}
}

// Middleware carrega e grava a sessão nas rotas da API. Arquivos da SPA não tocam no banco.
func (m *Manager) Middleware(next http.Handler) http.Handler {
	withSession := m.scs.LoadAndSave(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			withSession.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Identity devolve o usuário e a organização ativa; ok é falso sem login.
func (m *Manager) Identity(ctx context.Context) (userID, orgID string, ok bool) {
	userID, orgID = m.scs.GetString(ctx, keyUser), m.scs.GetString(ctx, keyOrg)
	return userID, orgID, userID != "" && orgID != ""
}

// Login troca o token da sessão (contra fixação de sessão) e guarda quem entrou.
func (m *Manager) Login(ctx context.Context, userID, orgID string) error {
	if err := m.scs.RenewToken(ctx); err != nil {
		return err
	}
	m.scs.Put(ctx, keyUser, userID)
	m.scs.Put(ctx, keyOrg, orgID)
	return nil
}

// Logout apaga a sessão.
func (m *Manager) Logout(ctx context.Context) error {
	return m.scs.Destroy(ctx)
}
