# notes-api

A small JSON API for text notes, written in Go using only the standard library.
Notes are kept in memory. Each note has a SHA-256 `checksum` of its text, which
sync clients use to detect changes without downloading the full text.

## Run

```bash
go run .        # listens on :8080 (set PORT to change it)
go test ./...
```

## API

| Method | Path | Success | Errors |
|---|---|---|---|
| GET | `/notes` | 200 + list of notes | |
| POST | `/notes` with body `{"text": "..."}` | 201 + the new note (`id`, `text`, `checksum`) | 400 if `text` is missing |
| GET | `/notes/{id}` | 200 + the note | 400 if `id` isn't a number, 404 if not found |
| DELETE | `/notes/{id}` | 204 (no body) | 400 if `id` isn't a number, 404 if not found |

Every `201` response means the note has been stored with a unique `id`.

## Example

```bash
curl -s -X POST localhost:8080/notes -d '{"text":"buy milk"}'
curl -s localhost:8080/notes
```

## Performance

Bulk import is the hot path: the nightly sync creates thousands of notes from
8 parallel workers, and must finish within its maintenance window.

- Changes to `Store.Create` must not reduce its throughput by more than 10%
  compared with the current release.
- Measure with `go test -bench` and compare runs with `benchstat`.
