// Package postgres は予約を PostgreSQL に保存する。
package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tsutsumi389/nakamise-service-kit/audit"
	kitevent "github.com/tsutsumi389/nakamise-service-kit/event"
	kitpg "github.com/tsutsumi389/nakamise-service-kit/postgres"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/adapter/event"
	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/adapter/postgres/sqlcgen"
	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/domain"
)

// Store は usecase.Store の実装。
type Store struct {
	pool   *pgxpool.Pool
	outbox *kitevent.Outbox
}

func NewStore(pool *pgxpool.Pool, outbox *kitevent.Outbox) *Store {
	return &Store{pool: pool, outbox: outbox}
}

func (s *Store) Create(ctx context.Context, r *domain.Reservation, key string) (*domain.Reservation, error) {
	saved := r
	err := kitpg.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		n, err := q.InsertReservation(ctx, sqlcgen.InsertReservationParams{
			ID: r.ID, ShopID: r.ShopID, Item: r.Item, Quantity: r.Quantity,
			Status: string(r.Status), IdempotencyKey: key, CreatedAt: r.CreatedAt,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			row, err := q.GetReservationByKey(ctx, sqlcgen.GetReservationByKeyParams{ShopID: r.ShopID, IdempotencyKey: key})
			if err != nil {
				return err
			}
			saved = toDomain(row)
			return nil
		}
		return s.record(ctx, tx, r, "reservation.create", "")
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (s *Store) Get(ctx context.Context, shopID, id string) (*domain.Reservation, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, domain.ErrNotFound
	}
	row, err := sqlcgen.New(s.pool).GetReservation(ctx, sqlcgen.GetReservationParams{ShopID: shopID, ID: id})
	if err != nil {
		return nil, notFound(err)
	}
	return toDomain(row), nil
}

func (s *Store) Update(ctx context.Context, shopID, id, action string, change func(*domain.Reservation) error) (*domain.Reservation, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, domain.ErrNotFound
	}
	var r *domain.Reservation
	err := kitpg.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		row, err := q.LockReservation(ctx, sqlcgen.LockReservationParams{ShopID: shopID, ID: id})
		if err != nil {
			return notFound(err)
		}
		r = toDomain(row)
		before := r.Status
		if err := change(r); err != nil {
			return err
		}
		if r.Status == before {
			return nil
		}
		if err := q.UpdateReservationStatus(ctx, sqlcgen.UpdateReservationStatusParams{ShopID: shopID, ID: id, Status: string(r.Status)}); err != nil {
			return err
		}
		return s.record(ctx, tx, r, action, before)
	})
	if err != nil {
		return nil, err
	}
	return r, nil
}

// record は、起きた出来事の送信予定と、操作の記録を残す。
func (s *Store) record(ctx context.Context, tx pgx.Tx, r *domain.Reservation, action string, before domain.Status) error {
	for _, e := range r.PullEvents() {
		m, err := event.Encode(e)
		if err != nil {
			return err
		}
		if err := s.outbox.Add(ctx, tx, r.ShopID, e.OccurredAt(), m); err != nil {
			return err
		}
	}
	return audit.Record(ctx, tx, audit.Entry{
		ShopID: r.ShopID, Action: action, Target: r.ID,
		Detail: map[string]any{"status_before": before, "status_after": r.Status},
	})
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

func toDomain(r sqlcgen.Reservation) *domain.Reservation {
	return &domain.Reservation{
		ID: r.ID, ShopID: r.ShopID, Item: r.Item, Quantity: r.Quantity,
		Status: domain.Status(r.Status), CreatedAt: r.CreatedAt,
	}
}
