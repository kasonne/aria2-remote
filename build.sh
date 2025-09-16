#!/bin/bash

# Build script for aria2-remote

BINARY_NAME="aria2-remote"
SOURCE_FILE="aria2-remote.go"
LDFLAGS="-s -w"

echo "Building aria2-remote binary..."

# Build for current platform
echo "Building for current platform..."
go build -ldflags="$LDFLAGS" -o "$BINARY_NAME" "$SOURCE_FILE"

if [ $? -eq 0 ]; then
    echo "✓ Built successfully: $BINARY_NAME"
    echo "Binary size: $(du -h $BINARY_NAME | cut -f1)"
else
    echo "✗ Build failed"
    exit 1
fi

# Optional: Build for multiple platforms
read -p "Do you want to build for multiple platforms? (y/N): " BUILD_MULTI

if [[ $BUILD_MULTI =~ ^[Yy]$ ]]; then
    echo "Building for multiple platforms..."
    
    # Linux AMD64
    echo "Building for Linux AMD64..."
    GOOS=linux GOARCH=amd64 go build -ldflags="$LDFLAGS" -o "${BINARY_NAME}-linux-amd64" "$SOURCE_FILE"
    
    # Windows AMD64
    echo "Building for Windows AMD64..."
    GOOS=windows GOARCH=amd64 go build -ldflags="$LDFLAGS" -o "${BINARY_NAME}-windows-amd64.exe" "$SOURCE_FILE"
    
    # macOS AMD64
    echo "Building for macOS AMD64..."
    GOOS=darwin GOARCH=amd64 go build -ldflags="$LDFLAGS" -o "${BINARY_NAME}-macos-amd64" "$SOURCE_FILE"
    
    # Linux ARM64
    echo "Building for Linux ARM64..."
    GOOS=linux GOARCH=arm64 go build -ldflags="$LDFLAGS" -o "${BINARY_NAME}-linux-arm64" "$SOURCE_FILE"
    
    echo "Multi-platform build complete!"
    ls -lh aria2-remote-*
fi

echo "
