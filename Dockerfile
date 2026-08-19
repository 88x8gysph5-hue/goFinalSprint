FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /server .

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /server ./server

COPY /web ./web  

RUN adduser -D appuser

USER appuser

EXPOSE 7540

ENV TODO_PORT=7540 
ENV TODO_DBFILE=/data/scheduler.db

CMD ["./server"]