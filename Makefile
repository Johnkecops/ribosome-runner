BINARY := ribosome-runner
CMD := ./cmd/ribosome-runner
LDFLAGS := -s -w

.PHONY: build run test bench vet clean build-all

build:
	@mkdir -p bin
	go build -ldflags="$(LDFLAGS)" -o bin/$(BINARY) $(CMD)

run: build
	./bin/$(BINARY)

test:
	go vet ./...
	go test -v -race ./...

bench:
	go test -bench=. -benchmem ./internal/bio/... ./internal/engine/...

build-all:
	@mkdir -p bin
	GOOS=darwin  GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o bin/$(BINARY)-darwin-arm64 $(CMD)
	GOOS=darwin  GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/$(BINARY)-darwin-amd64 $(CMD)
	GOOS=linux   GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/$(BINARY)-linux-amd64 $(CMD)
	GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/$(BINARY)-windows-amd64.exe $(CMD)

clean:
	rm -rf bin/
