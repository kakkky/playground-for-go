TEMPL_VERSION := v0.3.1118

.PHONY: gen test run vercel.build

gen:
	go run github.com/a-h/templ/cmd/templ@$(TEMPL_VERSION) generate
	go generate ./...

test:
	go test ./...

run:
	go run ./cmd/server

# Try Vercel's buildCommand locally (outputs the linux/amd64 server with the toolchain embedded to bin/server)
vercel.build:
	./script/build-vercel.sh
