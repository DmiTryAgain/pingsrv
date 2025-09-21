NAME := pingsrv
MAIN := main.go
PKG := `go list -mod=vendor -f {{.Dir}} ./...`
GOFLAGS=-mod=vendor

ifeq ($(RACE),1)
	GOFLAGS+=-race
endif

build:
	@CGO_ENABLED=0 go build $(GOFLAGS) -o ${NAME} $(MAIN)


mod:
	@go mod tidy
	@go mod vendor
	@git add vendor

fmt:
	@golangci-lint fmt

lint:
	@golangci-lint version
	@golangci-lint config verify
	@golangci-lint run
