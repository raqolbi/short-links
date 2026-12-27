# Short links

A small service that makes short links, and everything that people say you need if it gets busy: a cache, a second server, a queue, a copy of the database, and dividing the data. Each of them is built, broken and measured.

It belongs to the series *System Design from Scratch* on [raqolbi.my.id](https://raqolbi.my.id/notes/series/system-design/). Every part has a tag, `part-01` to `part-11`.

You need Go 1.27 and Docker.

```sh
docker compose up -d --wait
go test ./...
go run ./parts/01
```

The tests that need a database only run if you say where it is: `DATABASE_URL=postgres://shop:shop@localhost:5440/links go test ./...`

| Folder | What is in it |
| --- | --- |
| `cmd/links` | the service |
| `cmd/load` | visitors, as many as you like |
| `cmd/door` | stands in front of two servers and brings visitors to one that works |
| `internal/` | the parts from which these are made |
| `parts/` | one program per part, which prints the tables from the article |

The programs in `parts/` and the tests empty the tables that they use. So do not point `DATABASE_URL` at a database that you care about.

The numbers in the articles were measured on a small machine with two processor cores, on which the service, the database and the visitors all ran together. Yours will be different, and that is why the programs are here.

This code is meant for learning. In your own system, take what already exists: Caddy for the door, `golang.org/x/sync/singleflight` for the one question, and often just PostgreSQL for the rest.

*Bahasa Indonesia: [README.id.md](README.id.md)*
