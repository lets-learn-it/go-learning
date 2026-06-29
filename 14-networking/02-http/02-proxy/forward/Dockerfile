FROM golang:1.26-alpine AS build
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go build -o forward .

FROM alpine:3.24
WORKDIR /app
COPY --from=build /app/forward .
ENTRYPOINT ["./forward"]
