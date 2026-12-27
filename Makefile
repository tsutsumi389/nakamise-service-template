# TEST_DATABASE_URL に、データベースを作れる接続先を入れると、DBを使うテストも動く。
.PHONY: generate check lint test check-generated secrets

SQLC := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0

generate:
	cd templates/rich && $(SQLC) generate
	cd templates/simple && $(SQLC) generate

check: lint test

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	go vet ./...
	go mod tidy -diff

test:
	go test -race ./...

# 両方の型からサービスを作り、それぞれの検査を通す。
check-generated:
	@set -e; dir=$$(mktemp -d); \
	for type in rich simple; do \
		go run ./cmd/new -type $$type -name check-$$type -out $$dir/$$type; \
		$(MAKE) -C $$dir/$$type check; \
	done

# 秘密情報が混ざっていないかを、履歴を含めて調べる。
secrets:
	go run github.com/zricethezav/gitleaks/v8@v8.30.1 git --redact .
