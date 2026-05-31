#!/usr/bin/env bash

set -e
echo "Building Wails windows exe..."
wails build -platform windows/amd64
