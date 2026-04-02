FROM golang:1.26-alpine AS builder

WORKDIR /usr/src/app

COPY . /usr/src/app/

RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o ratimbum-db  cmd/main.go


FROM scratch

COPY --from=builder /usr/src/app/ratimbum-db .

EXPOSE 4590

CMD [ "./ratimbum-db" ]
