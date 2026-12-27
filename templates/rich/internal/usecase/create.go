package usecase

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/tsutsumi389/nakamise-service-kit/authn"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/domain"
)

// ErrKeyRequired は、二重の申し込みを防ぐ鍵がないことを表す。
var ErrKeyRequired = errors.New("idempotency_key が必要です")

// Create は予約を作る。
type Create struct{ Store Store }

type CreateInput struct {
	ShopID   string
	Item     string
	Quantity int32
	Key      string // 同じ鍵で送り直すと、最初の結果を返す
}

func (u Create) Do(ctx context.Context, in CreateInput) (*domain.Reservation, error) {
	if err := authn.RequireShop(ctx, in.ShopID); err != nil {
		return nil, err
	}
	if in.Key == "" {
		return nil, ErrKeyRequired
	}
	r, err := domain.New(uuid.NewV7().String(), in.ShopID, in.Item, in.Quantity, time.Now())
	if err != nil {
		return nil, err
	}
	saved, err := u.Store.Create(ctx, r, in.Key)
	if err != nil {
		return nil, err
	}
	if !saved.SameRequest(r) {
		return nil, domain.ErrKeyReused
	}
	return saved, nil
}
