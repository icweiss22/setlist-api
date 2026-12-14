# Setlist API

Which songs should you play if you have five minutes left on stage? The highest-rated song might use four minutes and leave no room for another. Two shorter songs can be a better choice.

This Go HTTP service maximizes total priority within a time budget. It preserves the order of the selected songs, so you can plan the flow before deciding what to cut.

## Try it locally

From this directory with Go 1.22 or later, run `go run .`. In another terminal run

```sh
curl -sS http://127.0.0.1:8080/v1/plan --json '{
  "limit_seconds": 300,
  "songs": [
    {"title":"Night Train","seconds":240,"priority":9},
    {"title":"Uptown","seconds":150,"priority":6},
    {"title":"Last Call","seconds":150,"priority":6}
  ]
}'
```

```json
{
  "songs": [
    {"title":"Uptown","seconds":150,"priority":6},
    {"title":"Last Call","seconds":150,"priority":6}
  ],
  "seconds":300,
  "priority":12
}
```

## Contract

- `POST /v1/plan` accepts one JSON object with a budget of 1–14,400 seconds and 1–100 songs. Each entry needs a nonblank title, positive integer seconds and integer priority from 1 to 100. Include tuning or transition time in each duration.
- Each input entry is available once. If nothing fits, the service returns an empty list with zero totals. Equal scores favor more playing time. Exact ties retain the earlier solution.
- Errors use an `error` field for malformed JSON or unknown fields (400), bodies over 64 KiB (413), unsupported media types (415) and invalid values (422).
- `GET /healthz` returns 204. The service listens on loopback and stores no data.

## Design and verification

[The planner](planner.go) solves the 0/1 knapsack problem. For each song it scans budgets in descending order so a choice can only extend a solution from the previous round. One row of scores and a decision table allow the planner to reconstruct the selected songs. For n songs and a budget of B seconds, time and space are O(nB). The request limits bound that table to about 1.44 million booleans per request.

Run `go test -race -cover ./...` and `go vet ./...`. [The tests](main_test.go) compare the planner with exhaustive enumeration on 500 seeded nine-song inputs and exercise the HTTP handlers without opening a port.
