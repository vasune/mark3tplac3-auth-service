FROM golang:1.26.3

WORKDIR /app

COPY mark3tplac3-auth-service/go.mod mark3tplac3-auth-service/go.sum ./
COPY mark3tplac3-shared /mark3tplac3-shared

RUN go mod download

COPY mark3tplac3-auth-service/ .

RUN go build -v -o auth-service ./cmd/auth

RUN apt-get update && apt-get install -y postgresql-client \
  && go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
  && ln -s /go/bin/migrate /usr/local/bin/migrate

COPY mark3tplac3-auth-service/migrations /app/migrations
COPY mark3tplac3-auth-service/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
CMD ["./auth-service"]