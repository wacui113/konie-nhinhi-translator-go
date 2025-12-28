#!/bin/bash

# Tạo thư mục output nếu chưa có
mkdir -p build/windows

# Build bản Windows (Cross-compile từ Linux/Mac)
echo "🔨 Building Windows binary..."
GOOS=windows GOARCH=amd64 go build -o build/windows/translator-go.exe .

# Copy các file cấu hình cần thiết
echo "📂 Copying configuration files..."
cp .env build/windows/.env.example
cp -r prompt build/windows/

echo "✅ Windows build completed in build/windows/"
echo "   - To run: Copy folder 'build/windows' to Windows machine and run translator-go.exe"

