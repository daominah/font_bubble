#!/bin/bash
set -e

echo "Building for Ubuntu..."
GOOS=linux GOARCH=amd64 go build -o main_gen_word_bubble main.go

echo "Build complete: main_gen_word_bubble (Linux amd64)"

