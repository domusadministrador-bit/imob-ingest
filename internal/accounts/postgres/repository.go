// Package postgres guarda códigos de login, usuários e organizações, pelo código do sqlc.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"imob/db/sqlc"
	"imob/internal/accounts"
)

// Repository implementa accounts.Repository.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository monta o repositório sobre o pool.
func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) CountCodesSince(ctx context.Context, email string, since time.Time) (int, error) {
	n, err := sqlc.New(r.pool).CountLoginCodesSince(ctx, sqlc.CountLoginCodesSinceParams{Email: email, Since: since})
	return int(n), err
}

func (r *Repository) CreateCode(ctx context.Context, email, hash string, expiresAt time.Time) error {
	return sqlc.New(r.pool).CreateLoginCode(ctx, sqlc.CreateLoginCodeParams{Email: email, CodeHash: hash, ExpiresAt: expiresAt})
}

func (r *Repository) LatestCode(ctx context.Context, email string, now time.Time) (accounts.Code, error) {
	row, err := sqlc.New(r.pool).GetLatestLoginCode(ctx, sqlc.GetLatestLoginCodeParams{Email: email, Now: now})
	if errors.Is(err, pgx.ErrNoRows) {
		return accounts.Code{}, accounts.ErrNotFound
	}
	if err != nil {
		return accounts.Code{}, err
	}
	return accounts.Code{ID: row.ID, Hash: row.CodeHash, Attempts: int(row.Attempts)}, nil
}

func (r *Repository) AddAttempt(ctx context.Context, codeID int64) error {
	return sqlc.New(r.pool).AddLoginCodeAttempt(ctx, codeID)
}

func (r *Repository) UseCode(ctx context.Context, codeID int64, at time.Time) (bool, error) {
	n, err := sqlc.New(r.pool).UseLoginCode(ctx, sqlc.UseLoginCodeParams{ID: codeID, UsedAt: &at})
	return n == 1, err
}

// Login devolve o usuário e a organização pessoal; no primeiro acesso, cria os dois.
func (r *Repository) Login(ctx context.Context, email string) (accounts.Identity, error) {
	var id accounts.Identity
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		user, err := q.CreateUser(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) { // já existia
			if user, err = q.GetUserByEmail(ctx, email); err != nil {
				return err
			}
			org, err := q.GetPersonalOrg(ctx, user)
			if err != nil {
				return fmt.Errorf("organização pessoal de %s: %w", user.String(), err)
			}
			id = accounts.Identity{UserID: user.String(), OrgID: org.String()}
			return nil
		}
		if err != nil {
			return err
		}
		org, err := q.CreateOrg(ctx, sqlc.CreateOrgParams{Kind: "personal", Name: accounts.PersonalOrgName, CreatedBy: user})
		if err != nil {
			return err
		}
		if err := q.CreateMembership(ctx, sqlc.CreateMembershipParams{OrgID: org, UserID: user, Role: "owner"}); err != nil {
			return err
		}
		id = accounts.Identity{UserID: user.String(), OrgID: org.String()}
		return nil
	})
	return id, err
}

func (r *Repository) Me(ctx context.Context, id accounts.Identity) (accounts.Me, error) {
	var userID, orgID pgtype.UUID
	if userID.Scan(id.UserID) != nil || orgID.Scan(id.OrgID) != nil {
		return accounts.Me{}, accounts.ErrNotFound
	}
	row, err := sqlc.New(r.pool).GetMe(ctx, sqlc.GetMeParams{UserID: userID, OrgID: orgID})
	if errors.Is(err, pgx.ErrNoRows) {
		return accounts.Me{}, accounts.ErrNotFound
	}
	if err != nil {
		return accounts.Me{}, err
	}
	return accounts.Me{UserID: row.UserID.String(), Email: row.Email, Name: row.Name, OrgID: row.OrgID.String(),
		OrgKind: row.OrgKind, OrgName: row.OrgName, Role: row.Role}, nil
}
