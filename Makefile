BINARY_NAME=hiraclaw
BUILD_DIR=build

.PHONY: build
build:
	@echo "🔨 Building Hiraclaw..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/hiraclaw
	@echo "✅ Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

.PHONY: run
run:
	go run ./cmd/hiraclaw

.PHONY: install
install:
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy

.PHONY: clean
clean:
	rm -rf $(BUILD_DIR)

.PHONY: setup-termux
setup-termux:
	pkg update && pkg upgrade -y
	pkg install golang git make termux-api -y
	curl -fsSL https://ollama.com/install.sh | sh