BINARY_NAME = streamHelper_backend
BUILD_PATH = D:\Project\streamhelper\$(BINARY_NAME).exe
MAIN_FILE = cmd/main.go

build:
	@echo "🔨 Building the project..."
	@go build -o "$(BUILD_PATH)" $(MAIN_FILE)
	@echo "✅ Build complete: $(BUILD_PATH)"

test:
	@echo "🧪 Running tests..."
	@go test -v ./...
	@echo "✅ Tests complete."

run: build
	@echo "🚀 Running the app..."
	@powershell -Command "& '$(BUILD_PATH)'"

migrate-up :
	@go run internal/db/migrate/main.go up

migrate-down :
	@go run internal/db/migrate/main.go down