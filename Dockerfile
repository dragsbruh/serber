FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ cmd/
COPY internal/ internal/

RUN go build -o /bin/serber ./cmd/serber/main.go

FROM alpine:latest

COPY --from=builder /bin/serber /bin/serber

CMD [ "/bin/serber" ]
