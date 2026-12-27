# nakamise-service-template

nakamise のサービスのひな型です。2種類あります。

| 型 | 向いているサービス | 構成 |
|---|---|---|
| `rich` | 状態の変化や計算の決まりが多い（order、payment、settlement、inventory、promotion、accounting、fulfillment） | `domain`（業務ルール）、`usecase`（操作）、`adapter`（API、DB、イベント）に分ける |
| `simple` | 保存と検索が中心（それ以外） | 受付と保存だけ |

どちらも動く見本を含みます。`rich` は予約、`simple` は予約イベントの履歴です。

## 新しいサービスを作る

```sh
go run github.com/tsutsumi389/nakamise-service-template/cmd/new@main -type rich -name order -out ./nakamise-order
```

できたコードはそのままビルドとテストが通ります。見本の部分を、作りたいサービスの内容に置き換えてください。

## ひな型を直す

`templates/rich` と `templates/simple` は、この場所でもビルドとテストができる普通の Go コードです。
`templates/common` は両方に入るファイルです。

```sh
export TEST_DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/postgres
make check
make check-generated
```

`rich` では、`domain` と `usecase` がDBや通信に依存するとテストが失敗します。
