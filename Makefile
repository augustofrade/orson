ORSON_CURRENT_VERSION := $(patsubst v%,%,$(shell git describe --tags --abbrev=0)) dev build
ORSON_BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ) dev build

build:
	go build \
	-ldflags="-X 'github.com/augustofrade/orson/internal.CurrentBuildVersion=$(ORSON_CURRENT_VERSION)' -X 'github.com/augustofrade/orson/internal.CurrentBuildDate=$(ORSON_BUILD_DATE)'" \
	-o ./orson
	echo "Build complete. Version: $(ORSON_CURRENT_VERSION)"

install-dev: build
	mv ./orson ~/.local/bin/orson