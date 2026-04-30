VERSION := dev-$(shell date +%Y-%m-%d_%H:%M:%S)
INSTALL_DIR := ~/pink-tools/pink-tts

build:
	go build -ldflags="-X main.version=$(VERSION)" -o pink-tts .

install: build
	mkdir -p $(INSTALL_DIR)
	cp pink-tts $(INSTALL_DIR)/pink-tts

setup:
	git config core.hooksPath .githooks
