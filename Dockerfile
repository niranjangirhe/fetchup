# The web version for a host such as Render: `todo online` with the viewer
# in it. It needs an online Postgres. See docs/HOSTING.md.
FROM node:22-alpine AS web
WORKDIR /src/apps/viewer
COPY apps/viewer/package.json apps/viewer/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY apps/viewer/ ./
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY --from=web /src/internal/webui/static/app internal/webui/static/app
# Render sets this one while it builds.
ARG RENDER_GIT_COMMIT=unknown
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=online+${RENDER_GIT_COMMIT}" -o /todo ./cmd/todo

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /todo /todo
ENTRYPOINT ["/todo", "online"]
