NAME = terraform-provider-onepassword
VERSION = 1.0.0
PLATFORMS = darwin_amd64 darwin_arm64 linux_amd64 linux_arm64 linux_arm linux_386 windows_amd64 windows_386 freebsd_386 freebsd_amd64

all: clean build

build:
	@mkdir -p dist
	@for p in $(PLATFORMS); do \
		os=$$(echo $$p | cut -d_ -f1); \
		arch=$$(echo $$p | cut -d_ -f2); \
		output=$(NAME)_$(VERSION)_$$os_$$arch; \
		if [ $$os = "windows" ]; then output=$$output.exe; fi; \
		echo "Building for $$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -o dist/$$output; \
	done

clean:
	rm -rf dist