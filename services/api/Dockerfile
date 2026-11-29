# Lumbung API container (ADR-0013: Render Free web service, Git-driven deploy).
# Build context: services/api. All configuration comes from environment variables.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Static, shell-less, non-root runtime image (ADR-0018).
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
ENV HTTP_ADDR=:8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
