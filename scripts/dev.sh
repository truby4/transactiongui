#!/usr/bin/env bash

set -e
echo "Starting Wails dev mode..."
wails dev -tags webkit2_41 -extensions go,gohtml
