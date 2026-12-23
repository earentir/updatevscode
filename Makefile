BINARY := updatevscode
BUILDDIR := builds

# Static binaries (no cgo).
export CGO_ENABLED := 0
LDFLAGS := -s -w

.PHONY: default build all clean test

default: build

build:
	go build -ldflags="$(LDFLAGS)" -o $(BINARY) .

test:
	go test ./...

all: $(BUILDDIR)/updatevscode-linux-amd64 \
	$(BUILDDIR)/updatevscode-windows-amd64.exe \
	$(BUILDDIR)/updatevscode-darwin-arm64

$(BUILDDIR):
	mkdir -p $(BUILDDIR)

$(BUILDDIR)/updatevscode-linux-amd64: $(BUILDDIR)
	GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o $@ .

$(BUILDDIR)/updatevscode-windows-amd64.exe: $(BUILDDIR)
	GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o $@ .

$(BUILDDIR)/updatevscode-darwin-arm64: $(BUILDDIR)
	GOOS=darwin GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o $@ .

clean:
	rm -f $(BINARY)
	rm -rf $(BUILDDIR)
