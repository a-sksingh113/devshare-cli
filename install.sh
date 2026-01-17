#!/bin/bash

# DevShare CLI Installation Script

set -e

echo "🔧 DevShare CLI Setup"
echo "====================="

# Check prerequisites
echo ""
echo "Checking prerequisites..."

# Check Go
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.22+ from https://golang.org/dl/"
    exit 1
fi
echo "✓ Go $(go version | awk '{print $3}')"

# Install dependencies
echo ""
echo "Installing dependencies..."
go mod download
echo "✓ Dependencies installed"

# Build CLI
echo ""
echo "Building CLI..."

# Build for current platform
GOOS=$(go env GOOS)
GOARCH=$(go env GOARCH)

if [ "$GOOS" = "windows" ]; then
    OUTPUT="devshare.exe"
else
    OUTPUT="devshare"
fi

go build -o "$OUTPUT" main.go
echo "✓ CLI built: $OUTPUT"

# Try to install globally
echo ""
read -p "Install CLI globally? (y/n): " INSTALL_GLOBAL

if [ "$INSTALL_GLOBAL" = "y" ]; then
    echo "Installing globally..."
    go install
    echo "✓ CLI installed globally"
    echo ""
    echo "You can now run 'devshare' from anywhere"
else
    echo ""
    echo "CLI is available at: $(pwd)/$OUTPUT"
    echo ""
    echo "To use it:"
    echo "  ./$OUTPUT login"
    echo "  ./$OUTPUT share --project <id> --ports '/:3000,/api:8000'"
fi

echo ""
echo "✅ CLI setup complete!"
echo ""
echo "Next steps:"
echo "1. Sign up at https://devshare.dev"
echo "2. Run: devshare login"
echo "3. Create a project in the dashboard"
echo "4. Run: devshare share --project <id> --ports '/:3000,/api:8000'"
