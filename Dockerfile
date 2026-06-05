FROM node:22-bookworm AS frontend-build
WORKDIR /src
COPY package.json ./
COPY frontend/package*.json frontend/
RUN npm ci --prefix frontend
COPY frontend frontend
RUN npm run build --prefix frontend

FROM golang:1.25-bookworm AS server-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY migrations migrations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/workstation-server ./cmd/workstation-server

FROM debian:bookworm-slim
WORKDIR /app
ENV PORT=63382
ENV WORKSTATION_ADDR=0.0.0.0:63382
ENV WORKSTATION_DB=/data/workstation-cfn-go.db
ENV WORKSTATION_PUBLIC_DIR=/app/frontend/build
COPY --from=server-build /out/workstation-server /app/workstation-server
COPY --from=frontend-build /src/frontend/build /app/frontend/build
COPY migrations /app/migrations
COPY services /app/services
COPY assets /app/assets
RUN mkdir -p /data
EXPOSE 63382
VOLUME ["/data"]
ENTRYPOINT ["/app/workstation-server"]
