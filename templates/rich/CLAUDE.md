# nakamise-__SERVICE__

@README.md

## 検査

```sh
docker run -d --name nakamise-test-db -e POSTGRES_PASSWORD=postgres -p 127.0.0.1:5432:5432 postgres:18-alpine
export TEST_DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/postgres
make check
```

- `TEST_DATABASE_URL` がないと、DBを使うテストは失敗せずに飛ばされます。設定せずに「テストが通った」と判断しないでください。
- 2回目からは `docker start nakamise-test-db` で動きます。Docker が使えない環境では、PostgreSQL 16 以上を直接動かしても構いません。
- NATS はテストの中で起動するので、用意は要りません。

## コードの場所

- `internal/domain`: 業務ルール。標準ライブラリだけを使う。
- `internal/usecase`: 操作と定期処理を1ファイルに1つずつ。DBと外部への窓口は、ここの interface で決める。
- `internal/adapter`: API（`rpc`）、DB（`postgres`）、イベントの受信（`event`）。
- `cmd/server/main.go`: 組み立て。`main_test.go` は、本物の PostgreSQL と NATS を使い、APIから通しで確かめる。

`domain` と `usecase` からDBや通信を使うと、`internal/arch_test.go` が失敗します。テストを緩めず、`usecase` の interface と `adapter` の実装に分けてください。
業務のエラーは `domain` に置き、`adapter/rpc` でAPIのエラーに置き換えます。

## 書き方

- `db/migrations` か `db/queries.sql` を変えたら `make generate` を実行し、できたコードもコミットします。`internal/adapter/postgres/sqlcgen` は手で直しません。
- 業務データの変更、イベントの送信（`Outbox.Add`）、操作の記録（`audit.Record`）は、同じトランザクションで行います。
- イベントは2回届くことも、順番が前後することもあります。どちらでも結果が変わらないように書きます。
- 呼び出し元に見せるエラーは `connect.NewError` で返します。それ以外のエラーは、共通部品がログに残し、中身を隠して返します。
- 他のサービスだけが使うAPIは、`authn.RequireService(ctx, "order")` のように、使うサービスの名前で絞ります。個人情報を返す店舗向けのAPIは、運営も通す `RequireShop` ではなく `RequireSeller` を使います。お金や個人情報を運営の担当の人だけに見せるときは、`RequireShopOrStaff` で役割を絞ります。
- 起動、認証、イベント、他のサービスの呼び出しは [nakamise-service-kit](https://github.com/tsutsumi389/nakamise-service-kit) を使い、ここで作り直しません。
- コメント、エラーの文、コミットの文は日本語で書きます。

## 他のリポジトリと合わせる変更

- APIかイベントを変えるときは、先に [nakamise-contracts](https://github.com/tsutsumi389/nakamise-contracts) を変えて main に入れ、`go get github.com/tsutsumi389/nakamise-contracts@<コミットID>` で取り込みます。
- 版は、タグではなくコミットIDで指定します。
- 動きを変えたら、main に入った後のコミットIDを [nakamise-platform](https://github.com/tsutsumi389/nakamise-platform) の `compose.yaml` の `__SERVICE__` に書きます。書くまで `make up` には反映されません。
- まだ nakamise-platform にないサービスは、その README の「サービスを増やす」に沿って加えます。
