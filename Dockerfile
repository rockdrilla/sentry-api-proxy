ARG GO_IMAGE=docker.io/library/golang:1.25.10-trixie
ARG BASE_IMAGE=gcr.io/distroless/static-debian13:nonroot

## ---

FROM ${GO_IMAGE} as build
SHELL [ "/bin/sh", "-ec" ]

ARG GOPROXY
ARG GOSUMDB
ARG GOPRIVATE

ARG RELMODE

WORKDIR /go/src

COPY . .

ENV GOMAXPROCS=4 \
    MALLOC_ARENA_MAX=4

RUN go env | grep -F -e GOPROXY -e GOSUMDB -e GOPRIVATE ; \
    make OUTDIR=/go/bin ; \
    make ci-clean

## ---

FROM ${BASE_IMAGE}

COPY --from=build /go/bin/sentry-api-proxy /bin/

ENTRYPOINT [ "/bin/sentry-api-proxy" ]
CMD [ ]

USER nonroot:nonroot
