FROM golang:1.27.5-alpine AS base
WORKDIR /app
ADD . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:latest
WORKDIR /app
RUN touch .env
COPY --from=base /app/main .
CMD ["./main"]
