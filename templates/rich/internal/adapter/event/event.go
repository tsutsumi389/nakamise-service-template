// Package event は、業務の出来事とイベントの定義を対応させる。
package event

import (
	"fmt"

	samplev1 "github.com/tsutsumi389/nakamise-contracts/gen/go/nakamise/sample/v1"
	"google.golang.org/protobuf/proto"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/domain"
)

// Encode は業務の出来事を、他のサービスに送る形に変える。
func Encode(e domain.Event) (proto.Message, error) {
	switch e := e.(type) {
	case domain.Confirmed:
		return &samplev1.ReservationConfirmed{ReservationId: e.ReservationID, Item: e.Item, Quantity: e.Quantity}, nil
	case domain.Cancelled:
		return &samplev1.ReservationCancelled{ReservationId: e.ReservationID}, nil
	}
	return nil, fmt.Errorf("送る形が決まっていない出来事です: %T", e)
}
