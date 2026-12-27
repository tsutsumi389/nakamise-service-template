package usecase

import (
	"context"
	"time"

	"github.com/tsutsumi389/nakamise-service-kit/authn"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/domain"
)

// Confirm は予約を確定する。
type Confirm struct{ Store Store }

func (u Confirm) Do(ctx context.Context, shopID, id string) (*domain.Reservation, error) {
	if err := authn.RequireShop(ctx, shopID); err != nil {
		return nil, err
	}
	return u.Store.Update(ctx, shopID, id, "reservation.confirm", func(r *domain.Reservation) error {
		return r.Confirm(time.Now())
	})
}
