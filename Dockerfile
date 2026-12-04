# Imagem para depurar a API com o Delve, a partir do GoLand (configuração "Go Remote").
#
#   docker compose up --build
#
# Porta 8080: API. Porta 2345: Delve.

FROM golang:1.27 AS build

# Delve compilado sem cgo, para rodar na imagem Alpine abaixo.
RUN CGO_ENABLED=0 go install github.com/go-delve/delve/cmd/dlv@v1.27.2

WORKDIR /src

# Baixa as dependências antes de copiar o código: a camada fica em cache enquanto
# go.mod e go.sum não mudam.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# -N desliga as otimizações e -l o inlining: sem isso o depurador pula linhas e
# não mostra algumas variáveis.
RUN CGO_ENABLED=0 go build -gcflags="all=-N -l" -o /out/api ./cmd/api

FROM alpine:3

COPY --from=build /go/bin/dlv /usr/local/bin/dlv
COPY --from=build /out/api /app/api

EXPOSE 8080 2345

# --continue inicia a API sem esperar o depurador; --accept-multiclient permite
# conectar e desconectar o GoLand quantas vezes quiser sem derrubar a API.
ENTRYPOINT ["dlv", "exec", "/app/api", \
    "--headless", "--listen=:2345", "--api-version=2", \
    "--accept-multiclient", "--continue", "--log"]
