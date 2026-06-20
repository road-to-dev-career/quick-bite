FROM golang:1.25-alpine

WORKDIR /app

#  パッケージでまずはインストール
COPY go.mod go.sum ./
RUN go mod download

RUN go install github.com/air-verse/air@v1.63.0 \
    && go install github.com/go-delve/delve/cmd/dlv@v1.25.2

# コードコピー
COPY . .

CMD ["air"]