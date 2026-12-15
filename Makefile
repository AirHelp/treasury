BUILD_TIME = $(shell date -u +'%Y-%m-%dT%H:%M:%SZ')
BUILD_DISTROS = darwin linux
BUILD_ARCH = amd64 arm64
GIT_COMMIT = $(shell git rev-parse HEAD)
GIT_TREE_STATE = $(shell test -n "`git status --porcelain`" && echo "dirty" || echo "clean")
GIT_IMPORT = github.com/AirHelp/treasury/version
GO_LDFLAGS = -X $(GIT_IMPORT).gitCommit=$(GIT_COMMIT) \
	-X $(GIT_IMPORT).gitTreeState=$(GIT_TREE_STATE) \
	-X $(GIT_IMPORT).buildDate=$(BUILD_TIME)

default: test

docker-test-build:
	docker-compose -f docker-compose.test.yml build --pull

fmt:
	docker-compose -f docker-compose.test.yml run --rm tests gofmt -s -w .

# vet runs the Go source code static analysis tool `vet` to find
# any common errors.
vet:
	docker-compose -f docker-compose.test.yml run --rm tests go vet -v ./...

test: docker-test-build fmt vet
	docker-compose -f docker-compose.test.yml run --rm tests

testall: test dev
	bats test/bats/tests.bats

build: test
	@rm -fr pkg
	@mkdir pkg
	@for distro in ${BUILD_DISTROS}; do \
		for arch in ${BUILD_ARCH}; do \
			GOOS=$${distro} GOARCH=$${arch} go build -ldflags "${GO_LDFLAGS}" -o pkg/$${distro}/$${arch}/treasury; \
			cd pkg/$${distro}/$${arch}; \
			tar -cjf ../../treasury-$${distro}-$${arch}.tar.bz2 treasury; \
			zip ../../treasury-$${distro}-$${arch}.zip treasury; \
			cd ../../..; \
		done \
	done

# Releases are built, signed (cosign) and published by goreleaser, see .goreleaser.yml.
# Do not upload unsigned binaries by hand.

dev:
	go build
