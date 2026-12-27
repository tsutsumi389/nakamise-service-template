// Package usecase は、APIから呼ばれる操作を1ファイルに1つずつ持つ。
package usecase

import (
	"context"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/domain"
)

// Store は予約の保存先。実装は adapter/postgres にある。
//
// 保存、起きた出来事の送信予定、操作の記録は、1つのトランザクションで行う。
type Store interface {
	// Create は予約を保存する。店舗と key の組が使用済みなら、保存せず既存の予約を返す。
	Create(ctx context.Context, r *domain.Reservation, key string) (*domain.Reservation, error)
	// Get は店舗の予約を返す。なければ domain.ErrNotFound を返す。
	Get(ctx context.Context, shopID, id string) (*domain.Reservation, error)
	// Update は予約を占有して change を適用し、保存する。
	Update(ctx context.Context, shopID, id, action string, change func(*domain.Reservation) error) (*domain.Reservation, error)
}
