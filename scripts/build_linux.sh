#!/bin/bash

# Tạo thư mục output nếu chưa có
mkdir -p build/linux

# Build bản Linux
echo "🔨 Building Linux binary..."
go build -o build/linux/translator-go .

# Copy các file cấu hình cần thiết
echo "📂 Copying configuration files..."
cp .env build/linux/.env.example
cp -r prompt build/linux/

echo "✅ Linux build completed in build/linux/"
echo "   - To run: cd build/linux && ./translator-go"

