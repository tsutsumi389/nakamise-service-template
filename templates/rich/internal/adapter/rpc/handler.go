// Package rpc は、APIの要求と返答を業務の言葉に置き換える。
package rpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	samplev1 "github.com/tsutsumi389/nakamise-contracts/gen/go/nakamise/sample/v1"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/domain"
	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/usecase"
)

// Handler は ReservationService の実装。
type Handler struct {
	Create  usecase.Create
	Get     usecase.Get
	Confirm usecase.Confirm
	Cancel  usecase.Cancel
}

func (h *Handler) CreateReservation(ctx context.Context, req *connect.Request[samplev1.CreateReservationRequest]) (*connect.Response[samplev1.CreateReservationResponse], error) {
	r, err := h.Create.Do(ctx, usecase.CreateInput{
		ShopID: req.Msg.GetShopId(), Item: req.Msg.GetItem(), Quantity: req.Msg.GetQuantity(), Key: req.Msg.GetIdempotencyKey(),
	})
	if err != nil {
		return nil, toError(err)
	}
	return connect.NewResponse(&samplev1.CreateReservationResponse{Reservation: toProto(r)}), nil
}

func (h *Handler) GetReservation(ctx context.Context, req *connect.Request[samplev1.GetReservationRequest]) (*connect.Response[samplev1.GetReservationResponse], error) {
	r, err := h.Get.Do(ctx, req.Msg.GetShopId(), req.Msg.GetReservationId())
	if err != nil {
		return nil, toError(err)
	}
	return connect.NewResponse(&samplev1.GetReservationResponse{Reservation: toProto(r)}), nil
}

func (h *Handler) ConfirmReservation(ctx context.Context, req *connect.Request[samplev1.ConfirmReservationRequest]) (*connect.Response[samplev1.ConfirmReservationResponse], error) {
	r, err := h.Confirm.Do(ctx, req.Msg.GetShopId(), req.Msg.GetReservationId())
	if err != nil {
		return nil, toError(err)
	}
	return connect.NewResponse(&samplev1.ConfirmReservationResponse{Reservation: toProto(r)}), nil
}

func (h *Handler) CancelReservation(ctx context.Context, req *connect.Request[samplev1.CancelReservationRequest]) (*connect.Response[samplev1.CancelReservationResponse], error) {
	r, err := h.Cancel.Do(ctx, req.Msg.GetShopId(), req.Msg.GetReservationId())
	if err != nil {
		return nil, toError(err)
	}
	return connect.NewResponse(&samplev1.CancelReservationResponse{Reservation: toProto(r)}), nil
}

// toError は業務のエラーをAPIのエラーに変える。それ以外はそのまま返し、server が中身を隠す。
func toError(err error) error {
	for code, targets := range map[connect.Code][]error{
		connect.CodeInvalidArgument:    {domain.ErrInvalidShop, domain.ErrInvalidItem, domain.ErrInvalidQuantity, usecase.ErrKeyRequired},
		connect.CodeFailedPrecondition: {domain.ErrCannotConfirm},
		connect.CodeAlreadyExists:      {domain.ErrKeyReused},
		connect.CodeNotFound:           {domain.ErrNotFound},
	} {
		for _, target := range targets {
			if errors.Is(err, target) {
				return connect.NewError(code, target)
			}
		}
	}
	return err
}

func toProto(r *domain.Reservation) *samplev1.Reservation {
	status := map[domain.Status]samplev1.ReservationStatus{
		domain.StatusPending:   samplev1.ReservationStatus_RESERVATION_STATUS_PENDING,
		domain.StatusConfirmed: samplev1.ReservationStatus_RESERVATION_STATUS_CONFIRMED,
		domain.StatusCancelled: samplev1.ReservationStatus_RESERVATION_STATUS_CANCELLED,
	}[r.Status]
	return &samplev1.Reservation{
		Id: r.ID, ShopId: r.ShopID, Item: r.Item, Quantity: r.Quantity,
		Status: status, CreatedAt: timestamppb.New(r.CreatedAt),
	}
}
