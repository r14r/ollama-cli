set shell := ["bash", "-eu", "-o", "pipefail", "-c"]

APP := "ollama-cli"
DEPLOY_DIR := "/Users/Shared/CLOUD/DeveloperTools/bin"
DEPLOY_TARGET := DEPLOY_DIR + "/" + APP

# Show available commands
help:
    @just --list

# Run the CLI from source
run *args:
    cd go && go run . {{args}}

# Static checks
check:
    cd go && go vet ./...

# Build standalone binary
build:
    mkdir -p dist/go
    cd go && go build -ldflags="-s -w" -o ../dist/go/{{APP}} .

# Install binary to DeveloperTools/bin
install: build
    mkdir -p {{DEPLOY_DIR}}
    cp dist/go/{{APP}} {{DEPLOY_TARGET}}
    chmod +x {{DEPLOY_TARGET}}
    echo "Deployed to {{DEPLOY_TARGET}}"
    @{{DEPLOY_TARGET}} --version

# Clean generated files
clean:
    rm -rf dist/go
