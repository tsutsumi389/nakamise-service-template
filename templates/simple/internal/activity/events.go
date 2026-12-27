package activity

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	samplev1 "github.com/tsutsumi389/nakamise-contracts/gen/go/nakamise/sample/v1"
	"github.com/tsutsumi389/nakamise-service-kit/event"

	"github.com/tsutsumi389/nakamise-service-template/templates/simple/internal/store"
)

// Subscribe は、履歴に残すイベントを登録する。
func Subscribe(s *event.Subscriber) {
	event.On(s, func(ctx context.Context, tx pgx.Tx, m event.Meta, e *samplev1.ReservationConfirmed) error {
		return add(ctx, tx, m, fmt.Sprintf("%s %d点の予約が確定しました", e.GetItem(), e.GetQuantity()))
	})
	event.On(s, func(ctx context.Context, tx pgx.Tx, m event.Meta, _ *samplev1.ReservationCancelled) error {
		return add(ctx, tx, m, "予約が取り消されました")
	})
}

func add(ctx context.Context, tx pgx.Tx, m event.Meta, message string) error {
	return store.New(tx).InsertActivity(ctx, store.InsertActivityParams{
		EventID: m.ID, ShopID: m.ShopID, Message: message, OccurredAt: m.OccurredAt,
	})
}
