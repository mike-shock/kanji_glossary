#!/bin/bash
GOOS=js GOARCH=wasm go build -o mpa.wasm mpa.go
