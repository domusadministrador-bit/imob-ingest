package accounts

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

var now = time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC)

type deps struct {
	repo  *MockRepository
	mail  *MockMailer
	codes *MockCodeGenerator
	svc   *Service
}

func newDeps(t *testing.T) deps {
	d := deps{repo: NewMockRepository(t), mail: NewMockMailer(t), codes: NewMockCodeGenerator(t)}
	clock := NewMockClock(t)
	clock.EXPECT().Now().Return(now).Maybe()
	d.svc = NewService(d.repo, d.mail, d.codes, clock)
	return d
}

func TestRequestCodeSendsCodeAndStoresHash(t *testing.T) {
	d := newDeps(t)
	d.repo.EXPECT().CountCodesSince(mock.Anything, "maria@exemplo.com", now.Add(-time.Hour)).Return(0, nil).Once()
	d.codes.EXPECT().NewCode().Return("042917").Once()
	d.repo.EXPECT().CreateCode(mock.Anything, "maria@exemplo.com", HashCode("maria@exemplo.com", "042917"), now.Add(CodeTTL)).Return(nil).Once()
	d.mail.EXPECT().Send(mock.Anything, []string{"maria@exemplo.com"}, mock.Anything, mock.MatchedBy(func(body string) bool {
		return strings.Contains(body, "042917")
	})).Return(nil).Once()

	if err := d.svc.RequestCode(context.Background(), " Maria@Exemplo.com "); err != nil {
		t.Fatal(err)
	}
}

func TestRequestCodeLimitsPerHour(t *testing.T) {
	d := newDeps(t)
	d.repo.EXPECT().CountCodesSince(mock.Anything, "maria@exemplo.com", mock.Anything).Return(MaxCodesPerHour, nil).Once()
	if err := d.svc.RequestCode(context.Background(), "maria@exemplo.com"); !errors.Is(err, ErrTooManyCodes) {
		t.Fatalf("erro = %v, esperado ErrTooManyCodes", err)
	}
}

func TestRequestCodeRejectsInvalidEmail(t *testing.T) {
	d := newDeps(t)
	if err := d.svc.RequestCode(context.Background(), "maria"); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("erro = %v", err)
	}
}

func TestVerifyCodeLogsIn(t *testing.T) {
	d := newDeps(t)
	d.repo.EXPECT().LatestCode(mock.Anything, "maria@exemplo.com", now).
		Return(Code{ID: 7, Hash: HashCode("maria@exemplo.com", "042917")}, nil).Once()
	d.repo.EXPECT().UseCode(mock.Anything, int64(7), now).Return(true, nil).Once()
	d.repo.EXPECT().Login(mock.Anything, "maria@exemplo.com").Return(Identity{UserID: "u1", OrgID: "o1"}, nil).Once()

	id, err := d.svc.VerifyCode(context.Background(), "Maria@exemplo.com", " 042917 ")
	if err != nil || id != (Identity{UserID: "u1", OrgID: "o1"}) {
		t.Fatalf("= %+v, %v", id, err)
	}
}

func TestVerifyCodeWrongCountsAttempt(t *testing.T) {
	d := newDeps(t)
	d.repo.EXPECT().LatestCode(mock.Anything, "maria@exemplo.com", now).
		Return(Code{ID: 7, Hash: HashCode("maria@exemplo.com", "042917")}, nil).Once()
	d.repo.EXPECT().AddAttempt(mock.Anything, int64(7)).Return(nil).Once()
	if _, err := d.svc.VerifyCode(context.Background(), "maria@exemplo.com", "111111"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("erro = %v", err)
	}
}

func TestVerifyCodeSameErrorForEveryFailure(t *testing.T) {
	ctx := context.Background()
	hash := HashCode("maria@exemplo.com", "042917")

	t.Run("sem código válido", func(t *testing.T) {
		d := newDeps(t)
		d.repo.EXPECT().LatestCode(mock.Anything, mock.Anything, mock.Anything).Return(Code{}, ErrNotFound).Once()
		if _, err := d.svc.VerifyCode(ctx, "maria@exemplo.com", "042917"); !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("erro = %v", err)
		}
	})
	t.Run("tentativas esgotadas, mesmo com o código certo", func(t *testing.T) {
		d := newDeps(t)
		d.repo.EXPECT().LatestCode(mock.Anything, mock.Anything, mock.Anything).Return(Code{ID: 7, Hash: hash, Attempts: MaxAttempts}, nil).Once()
		if _, err := d.svc.VerifyCode(ctx, "maria@exemplo.com", "042917"); !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("erro = %v", err)
		}
	})
	t.Run("usado por outro pedido ao mesmo tempo", func(t *testing.T) {
		d := newDeps(t)
		d.repo.EXPECT().LatestCode(mock.Anything, mock.Anything, mock.Anything).Return(Code{ID: 7, Hash: hash}, nil).Once()
		d.repo.EXPECT().UseCode(mock.Anything, int64(7), now).Return(false, nil).Once()
		if _, err := d.svc.VerifyCode(ctx, "maria@exemplo.com", "042917"); !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("erro = %v", err)
		}
	})
	t.Run("e-mail inválido", func(t *testing.T) {
		d := newDeps(t)
		if _, err := d.svc.VerifyCode(ctx, "maria", "042917"); !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("erro = %v", err)
		}
	})
}
