package usecase

import (
	"context"
	"time"

	"github.com/tsutsumi389/nakamise-service-kit/authn"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/domain"
)

// Cancel は予約を取り消す。
type Cancel struct{ Store Store }

func (u Cancel) Do(ctx context.Context, shopID, id string) (*domain.Reservation, error) {
	if err := authn.RequireShop(ctx, shopID); err != nil {
		return nil, err
	}
	return u.Store.Update(ctx, shopID, id, "reservation.cancel", func(r *domain.Reservation) error {
		return r.Cancel(time.Now())
	})
}
