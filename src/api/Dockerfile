FROM golang

WORKDIR /api
COPY . ./
RUN go build -o /usr/local/bin/simnotes ./cmd/api

ENTRYPOINT [ "/usr/local/bin/simnotes" ]
CMD [ "-db-path", "data/sqlite/sim_notes.db" ]