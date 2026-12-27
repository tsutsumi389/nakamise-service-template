# nakamise-__SERVICE__

（このサービスの役割を1文で書く）

## 開発

```sh
export TEST_DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/postgres
make check     # 形式、静的検査、テスト
make generate  # db/ を変えたあと
```

## 起動に必要な環境変数

`DATABASE_URL`、`NATS_URL`、`AUTH_ISSUER`、`AUTH_JWKS_URL`、`AUTH_AUDIENCE`。`PORT` の既定は 8080 です。
手元での起動は [nakamise-platform](https://github.com/tsutsumi389/nakamise-platform) を使います。

## 決まり

- テーブルへの問い合わせは、必ず `shop_id` で絞ります。
- 店舗のデータを扱う操作は、最初に `authn.RequireShop` を呼びます。
- 他のサービスのDBは読みません。APIかイベントを使います。
- `db/migrations` の適用済みのファイルは変えず、新しい番号で足します。
