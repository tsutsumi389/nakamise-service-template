// server は template-simple を起動する。
package main

import (
	"net/http"

	"connectrpc.com/connect"
	"github.com/tsutsumi389/nakamise-contracts/gen/go/nakamise/sample/v1/samplev1connect"
	"github.com/tsutsumi389/nakamise-service-kit/app"
	"github.com/tsutsumi389/nakamise-service-kit/event"

	"github.com/tsutsumi389/nakamise-service-template/templates/simple/db"
	"github.com/tsutsumi389/nakamise-service-template/templates/simple/internal/activity"
)

func main() {
	app.Main("template-simple", db.Migrations(), setup)
}

// setup はAPIとイベントの処理を組み立てる。
func setup(a *app.App) error {
	a.Server.Handle(func(opts ...connect.HandlerOption) (string, http.Handler) {
		return samplev1connect.NewActivityServiceHandler(&activity.Handler{DB: a.DB}, opts...)
	})
	sub := event.NewSubscriber(a.Name, a.DB, a.JS, a.Log)
	activity.Subscribe(sub)
	a.Go(sub.Run)
	return nil
}
