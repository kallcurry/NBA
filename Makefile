.PHONY: frontend test package
frontend:
	mkdir -p dist
	go run ./cmd/icon
	npm --prefix frontend ci --no-audit --no-fund
	npm --prefix frontend run build

test: frontend
	go vet -tags desktop,production,webkit2_41 ./...
	go test -tags desktop,production,webkit2_41 -race ./...

package: frontend
	./package.sh
