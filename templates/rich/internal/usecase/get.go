package usecase

import (
	"context"

	"github.com/tsutsumi389/nakamise-service-kit/authn"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/domain"
)

// Get は予約を1件返す。
type Get struct{ Store Store }

func (u Get) Do(ctx context.Context, shopID, id string) (*domain.Reservation, error) {
	if err := authn.RequireShop(ctx, shopID); err != nil {
		return nil, err
	}
	return u.Store.Get(ctx, shopID, id)
}
