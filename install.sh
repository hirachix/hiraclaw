#!/bin/bash

echo "🐺 HIRACLAW INSTALLER - Master Hirakoxs"

# Install dependencies
pkg update -y
pkg install golang git make termux-api -y

# Clone repo
git clone https://github.com/masterhirakoxs/hiraclaw ~/hiraclaw
cd ~/hiraclaw

# Install Go modules
go mod download
go mod tidy

# Build
make build

# Setup Ollama
echo "📦 Installing Ollama..."
curl -fsSL https://ollama.com/install.sh | sh

echo ""
echo "✅ INSTALLATION COMPLETE!"
echo ""
echo "To start Hiraclaw:"
echo "  cd ~/hiraclaw"
echo "  ./build/hiraclaw"
echo ""
echo "First, start Ollama in another terminal:"
echo "  ollama serve"
echo "  ollama pull llama3.2"