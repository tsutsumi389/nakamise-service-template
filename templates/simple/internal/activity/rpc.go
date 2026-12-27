// Package activity は、店舗で起きたことの履歴を残し、一覧を返す。
package activity

import (
	"context"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"
	samplev1 "github.com/tsutsumi389/nakamise-contracts/gen/go/nakamise/sample/v1"
	"github.com/tsutsumi389/nakamise-service-kit/authn"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tsutsumi389/nakamise-service-template/templates/simple/internal/store"
)

const (
	defaultPageSize = 50
	maxPageSize     = 100
)

// Handler は ActivityService の実装。
type Handler struct{ DB *pgxpool.Pool }

func (h *Handler) ListActivities(ctx context.Context, req *connect.Request[samplev1.ListActivitiesRequest]) (*connect.Response[samplev1.ListActivitiesResponse], error) {
	shopID := req.Msg.GetShopId()
	if err := authn.RequireShop(ctx, shopID); err != nil {
		return nil, err
	}
	size := req.Msg.GetPageSize()
	if size <= 0 {
		size = defaultPageSize
	}
	rows, err := store.New(h.DB).ListActivities(ctx, store.ListActivitiesParams{ShopID: shopID, Limit: min(size, maxPageSize)})
	if err != nil {
		return nil, err
	}
	res := &samplev1.ListActivitiesResponse{}
	for _, r := range rows {
		res.Activities = append(res.Activities, &samplev1.Activity{
			EventId: r.EventID, ShopId: r.ShopID, Message: r.Message, OccurredAt: timestamppb.New(r.OccurredAt),
		})
	}
	return connect.NewResponse(res), nil
}
