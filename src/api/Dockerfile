FROM golang:1.27.3 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY api ./api
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 go build -o /out/simnotes ./cmd/api

FROM alpine:3.25
WORKDIR /api
COPY --from=build /out/simnotes /usr/local/bin/simnotes

ENTRYPOINT [ "/usr/local/bin/simnotes" ]
CMD [ "-db-path", "/data/sqlite/sim_notes.db" ]
