# Atalhos para compilar, testar e rodar a API. Rode "make" para ver a lista.
#
# Os comandos evitam sintaxe exclusiva do bash ou do cmd, para funcionar no
# Windows (PowerShell/cmd) e no Linux/macOS.

ifeq ($(OS),Windows_NT)
EXE := .exe
RMDIR = powershell -NoProfile -Command "Remove-Item -Recurse -Force -ErrorAction SilentlyContinue $(1); exit 0"
else
RMDIR = rm -rf $(1)
endif

BINARY := bin/api$(EXE)

# Variáveis lidas pela aplicação. Podem ser trocadas na chamada:
#   make run LOG_LEVEL=info
#   make run APP_ENV=production
LOG_LEVEL ?= debug
APP_ENV ?= development
export LOG_LEVEL APP_ENV

.DEFAULT_GOAL := help
.PHONY: help build run test cover vet fmt tidy check clean up down logs

help:
	@echo Uso: make [comando]
	@echo Local
	@echo   build  compila a API em $(BINARY)
	@echo   run    roda a API na porta 8080
	@echo   test   roda os testes
	@echo   cover  roda os testes com cobertura
	@echo   vet    procura erros comuns no codigo
	@echo   fmt    formata o codigo
	@echo   tidy   organiza o go.mod e o go.sum
	@echo   check  fmt, vet e test: use antes de comitar
	@echo   clean  apaga a pasta bin
	@echo Docker, com depurador na porta 2345
	@echo   up     compila a imagem e sobe a API
	@echo   down   para a API
	@echo   logs   mostra os logs da API

build:
	go build -o $(BINARY) ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./...

cover:
	go test -cover ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

check: fmt vet test

clean:
	go clean
	$(call RMDIR,bin)

up:
	docker compose up --build -d
	@echo API em http://localhost:8080 e depurador em localhost:2345

down:
	docker compose down

logs:
	docker compose logs -f api
