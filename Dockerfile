FROM node:22-bookworm-slim AS frontend
WORKDIR /build
COPY package.json package-lock.json ./
RUN npm ci --include=dev
COPY tsconfig.json vite.config.mjs ./
COPY frontend ./frontend
RUN npm run build

FROM golang:1.25-alpine AS backend
WORKDIR /build
COPY server/go.mod server/go.sum server/*.go ./
RUN CGO_ENABLED=0 go build -o /viewer .

FROM alpine:3.23
WORKDIR /app/server
COPY --from=backend /viewer ./viewer
COPY server/templates ./templates
COPY server/assets ./assets
COPY --from=frontend /build/server/assets/dist ./assets/dist
COPY api/img /app/api/img
CMD ["./viewer"]
