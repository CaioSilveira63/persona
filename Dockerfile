# The build stages run on the builder's own architecture and Go cross-compiles.
# The defaults keep builders that do not set these variables working.
FROM --platform=${BUILDPLATFORM:-linux/amd64} node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web .
RUN npm run build

FROM --platform=${BUILDPLATFORM:-linux/amd64} golang:1.26.12-alpine AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY --from=web /src/internal/webui/dist internal/webui/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X github.com/CaioSilveira63/persona/internal/server.Version=$VERSION" -o /persona ./cmd/persona
RUN mkdir /data

FROM scratch
COPY --from=build /persona /persona
COPY LICENSE THIRD_PARTY_NOTICES /
# A new named volume takes its owner from this folder.
COPY --from=build --chown=99:100 /data /data
USER 99:100
ENV PERSONA_DB=/data/persona.db
EXPOSE 8080
ENTRYPOINT ["/persona"]
CMD ["serve"]
