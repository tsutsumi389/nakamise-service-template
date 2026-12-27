// Package domain は業務ルールだけを持つ。DBや通信のことは知らず、標準ライブラリだけを使う。
package domain

import (
	"errors"
	"strings"
	"time"
)

// Status は予約の状態。
type Status string

const (
	StatusPending   Status = "pending"   // 受付中
	StatusConfirmed Status = "confirmed" // 確定
	StatusCancelled Status = "cancelled" // 取消
)

const maxQuantity = 1000

var (
	ErrInvalidShop     = errors.New("店舗の指定が必要です")
	ErrInvalidItem     = errors.New("品名が必要です")
	ErrInvalidQuantity = errors.New("数量は1から1000までです")
	ErrCannotConfirm   = errors.New("取り消した予約は確定できません")
	ErrNotFound        = errors.New("予約が見つかりません")
	ErrKeyReused       = errors.New("同じ idempotency_key が別の内容で使われています")
)

// Reservation は予約。状態は必ずメソッドで変える。
type Reservation struct {
	ID        string
	ShopID    string
	Item      string
	Quantity  int32
	Status    Status
	CreatedAt time.Time

	events []Event
}

// New は受付中の予約を作る。
func New(id, shopID, item string, quantity int32, now time.Time) (*Reservation, error) {
	item = strings.TrimSpace(item)
	switch {
	case shopID == "":
		return nil, ErrInvalidShop
	case item == "":
		return nil, ErrInvalidItem
	case quantity < 1 || quantity > maxQuantity:
		return nil, ErrInvalidQuantity
	}
	return &Reservation{ID: id, ShopID: shopID, Item: item, Quantity: quantity, Status: StatusPending, CreatedAt: now}, nil
}

// SameRequest は、同じ内容の申し込みかを返す。
func (r *Reservation) SameRequest(o *Reservation) bool {
	return r.ShopID == o.ShopID && r.Item == o.Item && r.Quantity == o.Quantity
}

// Confirm は予約を確定する。確定済みなら何もしない。
func (r *Reservation) Confirm(now time.Time) error {
	switch r.Status {
	case StatusConfirmed:
		return nil
	case StatusCancelled:
		return ErrCannotConfirm
	}
	r.Status = StatusConfirmed
	r.events = append(r.events, Confirmed{ReservationID: r.ID, Item: r.Item, Quantity: r.Quantity, At: now})
	return nil
}

// Cancel は予約を取り消す。取消済みなら何もしない。
func (r *Reservation) Cancel(now time.Time) error {
	if r.Status == StatusCancelled {
		return nil
	}
	r.Status = StatusCancelled
	r.events = append(r.events, Cancelled{ReservationID: r.ID, At: now})
	return nil
}

// PullEvents は、起きた出来事を取り出して空にする。
func (r *Reservation) PullEvents() []Event {
	e := r.events
	r.events = nil
	return e
}
