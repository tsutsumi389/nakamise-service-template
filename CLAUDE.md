# nakamise-service-template

@README.md

## 検査

```sh
docker run -d --name nakamise-test-db -e POSTGRES_PASSWORD=postgres -p 127.0.0.1:5432:5432 postgres:18-alpine
export TEST_DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/postgres
make check
make check-generated  # 両方の型からサービスを作り、それぞれを検査する
```

- `TEST_DATABASE_URL` がないと、DBを使うテストは失敗せずに飛ばされます。設定せずに「テストが通った」と判断しないでください。
- 2回目からは `docker start nakamise-test-db` で動きます。Docker が使えない環境では、PostgreSQL 16 以上を直接動かしても構いません。
- NATS はテストの中で起動するので、用意は要りません。

## 直すときの注意

- `templates/` を変えたら、`make check` だけでなく `make check-generated` も通します。名前の置き換えで壊れることがあるためです。
- `db/` を変えたら `make generate` を実行し、できたコードもコミットします。
- 生成コマンドは、`templates/common` と、選んだ型のファイルを写し、`__SERVICE__` と見本のモジュール名を置き換えます（`cmd/new/main.go`）。
- `templates/rich/CLAUDE.md` と `templates/simple/CLAUDE.md` は、作ったサービスに入るファイルです。共通の決まりを変えるときは両方を直します。
- ひな型を直しても、すでに作ったサービスには反映されません。必要なら各サービスも直します。
- 依存の版は、タグではなくコミットIDで指定します。
- nakamise-platform の見本サービスに反映するには、main に入った後のコミットIDを、その `Makefile` の `TEMPLATE_VERSION` に書きます。
- コメント、エラーの文、コミットの文は日本語で書きます。
