// server は template-rich を起動する。
package main

import (
	"net/http"

	"connectrpc.com/connect"
	"github.com/tsutsumi389/nakamise-contracts/gen/go/nakamise/sample/v1/samplev1connect"
	"github.com/tsutsumi389/nakamise-service-kit/app"
	"github.com/tsutsumi389/nakamise-service-kit/event"

	"github.com/tsutsumi389/nakamise-service-template/templates/rich/db"
	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/adapter/postgres"
	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/adapter/rpc"
	"github.com/tsutsumi389/nakamise-service-template/templates/rich/internal/usecase"
)

func main() {
	app.Main("template-rich", db.Migrations(), setup)
}

// setup はAPIとイベントの処理を組み立てる。
func setup(a *app.App) error {
	store := postgres.NewStore(a.DB, event.NewOutbox(a.Name))
	h := &rpc.Handler{
		Create:  usecase.Create{Store: store},
		Get:     usecase.Get{Store: store},
		Confirm: usecase.Confirm{Store: store},
		Cancel:  usecase.Cancel{Store: store},
	}
	a.Server.Handle(func(opts ...connect.HandlerOption) (string, http.Handler) {
		return samplev1connect.NewReservationServiceHandler(h, opts...)
	})
	return nil
}
