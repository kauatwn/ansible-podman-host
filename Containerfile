FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS build

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src

# Copia e baixa as dependências (aproveita o cache do Podman)
COPY go.mod go.sum* ./
RUN go mod download

# Copia o código e compila o binário otimizado para a arquitetura alvo
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Imagem de execução Distroless sem shell ou gerenciador de pacotes (Ultra segura e leve)
FROM gcr.io/distroless/static-debian13:nonroot

LABEL org.opencontainers.image.title="Ansible Podman Host API"
LABEL org.opencontainers.image.description="Minimalist Go HTTP API deployed via Rootless Podman Quadlets and Ansible"
LABEL org.opencontainers.image.source="https://github.com/kauatwn/ansible-podman-host"

# Copia o executável do stage de build
COPY --from=build /out/api /api

USER nonroot

EXPOSE 8080

ENTRYPOINT ["/api"]
