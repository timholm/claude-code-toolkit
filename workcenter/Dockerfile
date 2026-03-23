FROM golang:1.22-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -ldflags="-s -w" -o /dashboard ./cmd/dashboard

FROM node:22-slim
RUN npm install -g @anthropic-ai/claude-code && npm cache clean --force
COPY --from=builder /dashboard /dashboard
USER 1001
EXPOSE 8080
ENTRYPOINT ["/dashboard"]
