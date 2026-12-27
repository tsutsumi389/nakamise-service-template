package activity_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	samplev1 "github.com/tsutsumi389/nakamise-contracts/gen/go/nakamise/sample/v1"
	"github.com/tsutsumi389/nakamise-service-kit/authn"
	"github.com/tsutsumi389/nakamise-service-kit/event"
	"github.com/tsutsumi389/nakamise-service-kit/postgres"
	"github.com/tsutsumi389/nakamise-service-kit/server"
	"github.com/tsutsumi389/nakamise-service-kit/testkit"
	"google.golang.org/protobuf/proto"

	"github.com/tsutsumi389/nakamise-service-template/templates/simple/db"
	"github.com/tsutsumi389/nakamise-service-template/templates/simple/internal/activity"
)

func TestActivities(t *testing.T) {
	pool, js := testkit.DB(t, db.Migrations()), testkit.NATS(t)
	log := slog.New(slog.DiscardHandler)
	sub := event.NewSubscriber("test", pool, js, log)
	activity.Subscribe(sub)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.RunAll(ctx, sub.Run, event.NewRelay(pool, js, log).Run) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})

	// 他のサービスの代わりに、イベントを出す。
	outbox := event.NewOutbox("reservation")
	start := time.Now()
	emit := func(shop string, at time.Duration, m proto.Message) {
		t.Helper()
		if err := postgres.InTx(ctx, pool, func(tx pgx.Tx) error { return outbox.Add(ctx, tx, shop, start.Add(at), m) }); err != nil {
			t.Fatal(err)
		}
	}
	emit("shop-a", 0, &samplev1.ReservationConfirmed{ReservationId: "1", Item: "茶碗", Quantity: 2})
	emit("shop-a", time.Second, &samplev1.ReservationCancelled{ReservationId: "1"})
	emit("shop-b", 0, &samplev1.ReservationCancelled{ReservationId: "2"})

	h := &activity.Handler{DB: pool}
	list := func(shop string, size int32) ([]*samplev1.Activity, error) {
		ctx := authn.WithPrincipal(ctx, authn.Principal{Subject: "u1", Kind: authn.KindSeller, ShopIDs: []string{"shop-a"}})
		res, err := h.ListActivities(ctx, connect.NewRequest(&samplev1.ListActivitiesRequest{ShopId: shop, PageSize: size}))
		if err != nil {
			return nil, err
		}
		return res.Msg.GetActivities(), nil
	}
	testkit.Eventually(t, "3件の履歴", func() bool {
		var n int
		return pool.QueryRow(ctx, `SELECT count(*) FROM activities`).Scan(&n) == nil && n == 3
	})

	got, err := list("shop-a", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].GetMessage() != "予約が取り消されました" || got[1].GetMessage() != "茶碗 2点の予約が確定しました" {
		t.Fatalf("got %v", got)
	}
	if got, err := list("shop-a", 1); err != nil || len(got) != 1 {
		t.Fatalf("got %v %v", got, err)
	}
	if _, err := list("shop-b", 0); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("他店舗の履歴が読めました: %v", err)
	}
}
