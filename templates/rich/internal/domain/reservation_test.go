package domain

import (
	"errors"
	"testing"
	"time"
)

var now = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

func TestNew(t *testing.T) {
	cases := []struct {
		name, shop, item string
		quantity         int32
		want             error
	}{
		{"正しい", "s", "茶碗", 1, nil},
		{"上限", "s", "茶碗", 1000, nil},
		{"店舗なし", "", "茶碗", 1, ErrInvalidShop},
		{"品名が空白", "s", " ", 1, ErrInvalidItem},
		{"数量0", "s", "茶碗", 0, ErrInvalidQuantity},
		{"上限超え", "s", "茶碗", 1001, ErrInvalidQuantity},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := New("1", c.shop, c.item, c.quantity, now); !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
}

func TestTransitions(t *testing.T) {
	confirm := func(r *Reservation) error { return r.Confirm(now) }
	cancel := func(r *Reservation) error { return r.Cancel(now) }
	cases := []struct {
		name   string
		steps  []func(*Reservation) error
		status Status
		events int
		want   error
	}{
		{"確定", []func(*Reservation) error{confirm}, StatusConfirmed, 1, nil},
		{"二重の確定", []func(*Reservation) error{confirm, confirm}, StatusConfirmed, 1, nil},
		{"確定後の取消", []func(*Reservation) error{confirm, cancel}, StatusCancelled, 2, nil},
		{"二重の取消", []func(*Reservation) error{cancel, cancel}, StatusCancelled, 1, nil},
		{"取消後の確定", []func(*Reservation) error{cancel, confirm}, StatusCancelled, 1, ErrCannotConfirm},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := New("1", "s", "茶碗", 1, now)
			if err != nil {
				t.Fatal(err)
			}
			for _, step := range c.steps {
				err = step(r)
			}
			if !errors.Is(err, c.want) || r.Status != c.status || len(r.PullEvents()) != c.events {
				t.Fatalf("got %v %+v", err, r)
			}
		})
	}
}
