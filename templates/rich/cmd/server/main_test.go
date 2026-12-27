package main

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"connectrpc.com/connect"
	samplev1 "github.com/tsutsumi389/nakamise-contracts/gen/go/nakamise/sample/v1"
	"github.com/tsutsumi389/nakamise-contracts/gen/go/nakamise/sample/v1/samplev1connect"
	"github.com/tsutsumi389/nakamise-service-kit/app"
	"github.com/tsutsumi389/nakamise-service-kit/authn"
	"github.com/tsutsumi389/nakamise-service-kit/server"
	"github.com/tsutsumi389/nakamise-service-kit/testkit"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/db"
)

// shopVerifier は、トークンの文字列をそのまま出店者の店舗IDとして扱う。
type shopVerifier struct{}

func (shopVerifier) Verify(_ context.Context, token string) (authn.Principal, error) {
	return authn.Principal{Subject: "seller-of-" + token, Kind: authn.KindSeller, ShopIDs: []string{token}}, nil
}

func newService(t *testing.T) (*app.App, func(shop string) samplev1connect.ReservationServiceClient) {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	pool := testkit.DB(t, db.Migrations())
	srv, err := server.New("", shopVerifier{}, log, pool.Ping)
	if err != nil {
		t.Fatal(err)
	}
	a := &app.App{Name: "test", Log: log, DB: pool, Server: srv}
	if err := setup(a); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return a, func(shop string) samplev1connect.ReservationServiceClient {
		return samplev1connect.NewReservationServiceClient(ts.Client(), ts.URL, connect.WithInterceptors(bearer(shop)))
	}
}

func bearer(token string) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			req.Header().Set("Authorization", "Bearer "+token)
			return next(ctx, req)
		}
	}
}

func createReq(key string, quantity int32) *connect.Request[samplev1.CreateReservationRequest] {
	return connect.NewRequest(&samplev1.CreateReservationRequest{ShopId: "shop-a", Item: "茶碗", Quantity: quantity, IdempotencyKey: key})
}

func wantCode(t *testing.T, err error, want connect.Code) {
	t.Helper()
	if err == nil || connect.CodeOf(err) != want {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func count(t *testing.T, a *app.App, query string) (n int) {
	t.Helper()
	if err := a.DB.QueryRow(t.Context(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestReservationLifecycle(t *testing.T) {
	a, as := newService(t)
	c, ctx := as("shop-a"), t.Context()

	created, err := c.CreateReservation(ctx, createReq("k1", 2))
	if err != nil {
		t.Fatal(err)
	}
	id := created.Msg.GetReservation().GetId()

	again, err := c.CreateReservation(ctx, createReq("k1", 2))
	if err != nil || again.Msg.GetReservation().GetId() != id {
		t.Fatalf("送り直しで別の予約ができました: %v %v", again, err)
	}
	_, err = c.CreateReservation(ctx, createReq("k1", 3))
	wantCode(t, err, connect.CodeAlreadyExists)
	_, err = c.CreateReservation(ctx, createReq("k2", 0))
	wantCode(t, err, connect.CodeInvalidArgument)
	_, err = c.CreateReservation(ctx, createReq("", 1))
	wantCode(t, err, connect.CodeInvalidArgument)

	// 同時に確定しても、イベントは1件だけ出る。
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			if _, err := c.ConfirmReservation(ctx, connect.NewRequest(&samplev1.ConfirmReservationRequest{ShopId: "shop-a", ReservationId: id})); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := count(t, a, `SELECT count(*) FROM kit.outbox`); n != 1 {
		t.Fatalf("イベントが %d 件あります", n)
	}

	got, err := c.GetReservation(ctx, connect.NewRequest(&samplev1.GetReservationRequest{ShopId: "shop-a", ReservationId: id}))
	if err != nil || got.Msg.GetReservation().GetStatus() != samplev1.ReservationStatus_RESERVATION_STATUS_CONFIRMED {
		t.Fatalf("got %v %v", got, err)
	}

	if _, err := c.CancelReservation(ctx, connect.NewRequest(&samplev1.CancelReservationRequest{ShopId: "shop-a", ReservationId: id})); err != nil {
		t.Fatal(err)
	}
	_, err = c.ConfirmReservation(ctx, connect.NewRequest(&samplev1.ConfirmReservationRequest{ShopId: "shop-a", ReservationId: id}))
	wantCode(t, err, connect.CodeFailedPrecondition)

	var actions, actor string
	if err := a.DB.QueryRow(ctx, `SELECT string_agg(action, ',' ORDER BY id), min(actor_id) FROM kit.audit_log`).Scan(&actions, &actor); err != nil {
		t.Fatal(err)
	}
	if actions != "reservation.create,reservation.confirm,reservation.cancel" || actor != "seller-of-shop-a" {
		t.Fatalf("操作の記録: %s %s", actions, actor)
	}
}

func TestOtherShopIsDenied(t *testing.T) {
	_, as := newService(t)
	ctx := t.Context()
	created, err := as("shop-a").CreateReservation(ctx, createReq("k1", 1))
	if err != nil {
		t.Fatal(err)
	}
	id := created.Msg.GetReservation().GetId()
	other := as("shop-b")

	calls := map[string]func(shop string) error{
		"取得": func(shop string) error {
			_, err := other.GetReservation(ctx, connect.NewRequest(&samplev1.GetReservationRequest{ShopId: shop, ReservationId: id}))
			return err
		},
		"確定": func(shop string) error {
			_, err := other.ConfirmReservation(ctx, connect.NewRequest(&samplev1.ConfirmReservationRequest{ShopId: shop, ReservationId: id}))
			return err
		},
		"取消": func(shop string) error {
			_, err := other.CancelReservation(ctx, connect.NewRequest(&samplev1.CancelReservationRequest{ShopId: shop, ReservationId: id}))
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			wantCode(t, call("shop-a"), connect.CodePermissionDenied) // 他店舗を名乗る
			wantCode(t, call("shop-b"), connect.CodeNotFound)         // 自店舗から他店舗のIDを指す
		})
	}
	_, err = other.CreateReservation(ctx, createReq("k2", 1))
	wantCode(t, err, connect.CodePermissionDenied)
}

func TestMalformedID(t *testing.T) {
	_, as := newService(t)
	_, err := as("shop-a").GetReservation(t.Context(), connect.NewRequest(&samplev1.GetReservationRequest{ShopId: "shop-a", ReservationId: strings.Repeat("x", 36)}))
	wantCode(t, err, connect.CodeNotFound)
}
