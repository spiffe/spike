#    \\ SPIKE: Secure your secrets with SPIFFE. — https://spike.ist/
#  \\\\\ Copyright 2024-present SPIKE contributors.
# \\\\\\\ SPDX-License-Identifier: Apache-2.0

FROM --platform=$BUILDPLATFORM golang:1.27.1 AS builder
ARG BUILDPLATFORM
ARG TARGETPLATFORM
ARG TARGETOS
ARG TARGETARCH
ARG APPVERSION

ENV GOOS=$TARGETOS \
    GOARCH=$TARGETARCH \
    APPVERSION=$APPVERSION

WORKDIR /workspace

# Download dependencies first (better layer caching)
COPY go.mod go.sum ./
# Copy local SDK (required when using replace directive for development)
# COPY spike-sdk-go/ ./spike-sdk-go/
RUN go mod download

# Copy the app source code
COPY . .

# Build the app for the target architecture
RUN echo "Building SPIKE Bootstrap on $BUILDPLATFORM targeting $TARGETPLATFORM"
# buildx.sh requires ./app/$appName/cmd/main.go to exist.
# Here, $appName is "bootstrap":
RUN ./hack/docker/buildx.sh ${TARGETARCH} bootstrap

# Target distroless static base image for static binaries
FROM gcr.io/distroless/static AS bootstrap
# Redefine the ARG in this stage to make it available
ARG APPVERSION

# Copy with numeric UID ownership
COPY --from=builder --chown=1000:1000 /workspace/bootstrap /bootstrap

# Run as non-root.
USER 1000

# Apply labels to the final image
LABEL maintainers="SPIKE Maintainers <maintainers@spike.ist>" \
      version="${APPVERSION}" \
      website="https://spike.ist/" \
      repo="https://github.com/spiffe/spike" \
      documentation="https://spike.ist/" \
      contact="https://spike.ist/community/contact/" \
      community="https://spike.ist/community/hello/" \
      changelog="https://spike.ist/tracking/changelog/" \
      org.opencontainers.image.title="SPIKE Bootstrap" \
      org.opencontainers.image.description="SPIKE Bootstrap initializes SPIKE Nexus by securely distributing root key shares to SPIKE Keepers." \
      org.opencontainers.image.source="https://github.com/spiffe/spike" \
      org.opencontainers.image.licenses="Apache-2.0"

ENTRYPOINT ["/bootstrap"]
