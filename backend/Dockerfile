# Stage 1: compile
FROM golang:1.27.5-alpine AS build
WORKDIR /src

# Copy the module files first so downloads are cached until they change
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Stage 2: run
FROM alpine:3.24
RUN adduser -D -u 10001 pavos
COPY --from=build /out/api /usr/local/bin/api
USER pavos
EXPOSE 8080
ENTRYPOINT ["api"]