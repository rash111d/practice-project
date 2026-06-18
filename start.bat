@echo off

start cmd /k "cd projecthub-backend && go run cmd/main.go"

start cmd /k "cd projecthub-frontend && npm run dev"