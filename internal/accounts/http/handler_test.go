package accountshttp

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/mock"

	"imob/internal/accounts"
	applog "imob/internal/platform/log"
)

func setup(t *testing.T) (*mockservice, *mocksessions, humatest.TestAPI) {
	svc, s := newMockservice(t), newMocksessions(t)
	_, api := humatest.New(t)
	New(svc, s, applog.Discard()).Register(api)
	return svc, s, api
}

func TestRequestCode(t *testing.T) {
	svc, _, api := setup(t)
	svc.EXPECT().RequestCode(mock.Anything, "maria@exemplo.com").Return(nil).Once()
	svc.EXPECT().RequestCode(mock.Anything, "maria").Return(accounts.ErrInvalidEmail).Once()
	svc.EXPECT().RequestCode(mock.Anything, "muito@exemplo.com").Return(accounts.ErrTooManyCodes).Once()
	svc.EXPECT().RequestCode(mock.Anything, "smtp@exemplo.com").Return(errors.New("smtp fora")).Once()

	for email, want := range map[string]int{
		"maria@exemplo.com": http.StatusNoContent, "maria": http.StatusUnprocessableEntity,
		"muito@exemplo.com": http.StatusTooManyRequests, "smtp@exemplo.com": http.StatusInternalServerError,
	} {
		if resp := api.Post("/auth/code/request", map[string]any{"email": email}); resp.Code != want {
			t.Errorf("%s: %d, esperado %d (%s)", email, resp.Code, want, resp.Body.String())
		}
	}
}

func TestVerifyCodeOpensSession(t *testing.T) {
	svc, s, api := setup(t)
	id := accounts.Identity{UserID: "u1", OrgID: "o1"}
	svc.EXPECT().VerifyCode(mock.Anything, "maria@exemplo.com", "042917").Return(id, nil).Once()
	s.EXPECT().Login(mock.Anything, "u1", "o1").Return(nil).Once()
	svc.EXPECT().Me(mock.Anything, id).Return(accounts.Me{UserID: "u1", Email: "maria@exemplo.com", OrgID: "o1",
		OrgKind: "personal", OrgName: "Conta pessoal", Role: "owner"}, nil).Once()

	resp := api.Post("/auth/code/verify", map[string]any{"email": "maria@exemplo.com", "code": "042917"})
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"email":"maria@exemplo.com"`) {
		t.Fatalf("%d %s", resp.Code, resp.Body.String())
	}
}

func TestVerifyCodeInvalid(t *testing.T) {
	svc, _, api := setup(t) // a sessão não pode ser aberta
	svc.EXPECT().VerifyCode(mock.Anything, mock.Anything, mock.Anything).Return(accounts.Identity{}, accounts.ErrInvalidCode).Once()
	if resp := api.Post("/auth/code/verify", map[string]any{"email": "maria@exemplo.com", "code": "1"}); resp.Code != http.StatusBadRequest {
		t.Fatalf("%d", resp.Code)
	}
}

func TestMe(t *testing.T) {
	svc, s, api := setup(t)
	s.EXPECT().Identity(mock.Anything).Return("", "", false).Once()
	if resp := api.Get("/me"); resp.Code != http.StatusUnauthorized {
		t.Errorf("sem login: %d", resp.Code)
	}

	// Removido da organização depois do login: perde o acesso na hora.
	s.EXPECT().Identity(mock.Anything).Return("u1", "o1", true).Once()
	svc.EXPECT().Me(mock.Anything, accounts.Identity{UserID: "u1", OrgID: "o1"}).Return(accounts.Me{}, accounts.ErrNotFound).Once()
	s.EXPECT().Logout(mock.Anything).Return(nil).Once()
	if resp := api.Get("/me"); resp.Code != http.StatusUnauthorized {
		t.Errorf("membro removido: %d", resp.Code)
	}
}

func TestLogout(t *testing.T) {
	_, s, api := setup(t)
	s.EXPECT().Logout(mock.Anything).Return(nil).Once()
	if resp := api.Post("/auth/logout"); resp.Code != http.StatusNoContent {
		t.Errorf("%d", resp.Code)
	}
}
