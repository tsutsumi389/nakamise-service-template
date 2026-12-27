package domain

import "time"

// Event は業務で起きた出来事。
type Event interface {
	OccurredAt() time.Time
}

// Confirmed は予約の確定。
type Confirmed struct {
	ReservationID string
	Item          string
	Quantity      int32
	At            time.Time
}

func (e Confirmed) OccurredAt() time.Time { return e.At }

// Cancelled は予約の取消。
type Cancelled struct {
	ReservationID string
	At            time.Time
}

func (e Cancelled) OccurredAt() time.Time { return e.At }
