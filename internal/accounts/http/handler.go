// Package accountshttp expõe o login e a conta na API: pedir e conferir o código, sair e
// GET /me. Só converte; quem guarda a sessão é o platform/session.
package accountshttp

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"imob/internal/accounts"
)

type service interface {
	RequestCode(ctx context.Context, email string) error
	VerifyCode(ctx context.Context, email, code string) (accounts.Identity, error)
	Me(ctx context.Context, id accounts.Identity) (accounts.Me, error)
}

// sessions é a sessão do navegador.
type sessions interface {
	Identity(ctx context.Context) (userID, orgID string, ok bool)
	Login(ctx context.Context, userID, orgID string) error
	Logout(ctx context.Context) error
}

// Handler registra as rotas da conta.
type Handler struct {
	svc      service
	sessions sessions
	log      *slog.Logger
}

// New monta o adaptador.
func New(svc service, s sessions, log *slog.Logger) *Handler {
	return &Handler{svc: svc, sessions: s, log: log}
}

type requestCodeInput struct {
	Body struct {
		Email string `json:"email" maxLength:"254" doc:"E-mail que vai receber o código"`
	}
}

type verifyCodeInput struct {
	Body struct {
		Email string `json:"email" maxLength:"254"`
		Code  string `json:"code" maxLength:"12" doc:"Código de 6 dígitos recebido por e-mail"`
	}
}

// Me é a conta logada e a organização ativa.
type Me struct {
	UserID  string `json:"user_id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	OrgID   string `json:"org_id"`
	OrgKind string `json:"org_kind" enum:"personal,agency"`
	OrgName string `json:"org_name"`
	Role    string `json:"role" enum:"owner,admin,member"`
}

type meOutput struct{ Body Me }

// Register registra as rotas no grupo /api/v1.
func (h *Handler) Register(api huma.API) {
	tags := []string{"Conta"}
	huma.Register(api, huma.Operation{
		OperationID: "request-login-code", Method: http.MethodPost, Path: "/auth/code/request", Tags: tags,
		Summary:       "Pedir código de acesso",
		Description:   "Manda um código de 6 dígitos para o e-mail. A resposta é a mesma para e-mail com ou sem conta: a conta nasce no primeiro acesso.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnprocessableEntity, http.StatusTooManyRequests},
	}, h.requestCode)
	huma.Register(api, huma.Operation{
		OperationID: "verify-login-code", Method: http.MethodPost, Path: "/auth/code/verify", Tags: tags,
		Summary: "Entrar com o código", Description: "Confere o código e abre a sessão (cookie).",
		Errors: []int{http.StatusBadRequest},
	}, h.verifyCode)
	huma.Register(api, huma.Operation{
		OperationID: "logout", Method: http.MethodPost, Path: "/auth/logout", Tags: tags,
		Summary: "Sair", DefaultStatus: http.StatusNoContent,
	}, h.logout)
	huma.Register(api, huma.Operation{
		OperationID: "get-me", Method: http.MethodGet, Path: "/me", Tags: tags,
		Summary: "Conta logada", Errors: []int{http.StatusUnauthorized},
	}, h.me)
}

func (h *Handler) requestCode(ctx context.Context, in *requestCodeInput) (*struct{}, error) {
	err := h.svc.RequestCode(ctx, in.Body.Email)
	switch {
	case err == nil:
		return nil, nil
	case errors.Is(err, accounts.ErrInvalidEmail):
		return nil, huma.Error422UnprocessableEntity("Informe um e-mail válido.")
	case errors.Is(err, accounts.ErrTooManyCodes):
		return nil, huma.Error429TooManyRequests("Muitos pedidos de código para este e-mail. Tente de novo daqui a uma hora.")
	}
	h.log.Error("falha ao mandar o código de acesso", "erro", err)
	return nil, huma.Error500InternalServerError("Não foi possível mandar o código agora. Tente de novo em alguns minutos.")
}

func (h *Handler) verifyCode(ctx context.Context, in *verifyCodeInput) (*meOutput, error) {
	id, err := h.svc.VerifyCode(ctx, in.Body.Email, in.Body.Code)
	if errors.Is(err, accounts.ErrInvalidCode) {
		return nil, huma.Error400BadRequest("Código inválido ou vencido. Confira o e-mail ou peça um novo código.")
	}
	if err != nil {
		h.log.Error("falha ao conferir o código de acesso", "erro", err)
		return nil, huma.Error500InternalServerError("Não foi possível entrar agora.")
	}
	if err := h.sessions.Login(ctx, id.UserID, id.OrgID); err != nil {
		h.log.Error("falha ao abrir a sessão", "erro", err)
		return nil, huma.Error500InternalServerError("Não foi possível entrar agora.")
	}
	return h.loadMe(ctx, id)
}

func (h *Handler) logout(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := h.sessions.Logout(ctx); err != nil {
		h.log.Error("falha ao sair", "erro", err)
		return nil, huma.Error500InternalServerError("Não foi possível sair agora.")
	}
	return nil, nil
}

func (h *Handler) me(ctx context.Context, _ *struct{}) (*meOutput, error) {
	userID, orgID, ok := h.sessions.Identity(ctx)
	if !ok {
		return nil, huma.Error401Unauthorized("Entre para continuar.")
	}
	out, err := h.loadMe(ctx, accounts.Identity{UserID: userID, OrgID: orgID})
	if err != nil && errors.Is(err, errGone) {
		// O usuário saiu da organização desde o login: a sessão perde o valor na hora.
		_ = h.sessions.Logout(ctx)
		return nil, huma.Error401Unauthorized("Entre para continuar.")
	}
	return out, err
}

var errGone = errors.New("conta ou organização não existe mais")

func (h *Handler) loadMe(ctx context.Context, id accounts.Identity) (*meOutput, error) {
	m, err := h.svc.Me(ctx, id)
	if errors.Is(err, accounts.ErrNotFound) {
		return nil, errGone
	}
	if err != nil {
		h.log.Error("falha ao ler a conta", "erro", err)
		return nil, huma.Error500InternalServerError("Não foi possível ler a conta agora.")
	}
	return &meOutput{Body: Me{UserID: m.UserID, Email: m.Email, Name: m.Name, OrgID: m.OrgID, OrgKind: m.OrgKind,
		OrgName: m.OrgName, Role: m.Role}}, nil
}
