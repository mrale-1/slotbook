FROM node:24-alpine AS web
WORKDIR /src
COPY web/package*.json ./
RUN npm ci --no-fund --no-audit
COPY web/ ./
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go schema.sql ./
RUN CGO_ENABLED=0 go build -trimpath -o /slotbook .

FROM alpine:3.23
WORKDIR /app
COPY --from=backend /slotbook .
COPY --from=web /src/dist ./web/dist
USER 10001
EXPOSE 8080
ENTRYPOINT ["./slotbook"]
