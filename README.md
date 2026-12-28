# Flaggo

Flaggo is a lightweight feature-flag service backed by a [KVGo](https://github.com/ssenthilnathan3/kvgo) cluster. It provides an admin API, deterministic percentage rollouts, a public evaluation endpoint, and an embedded dashboard.

## Features

- Projects and environments
- Boolean flags with percentage rollouts
- Stable user targeting based on project, environment, flag, and subject
- Raft-committed storage through KVGo
- Leader-aware KVGo client retries
- Bearer-protected administration API
- Embedded dependency-free dashboard
- Three-node Docker Compose deployment

## Quick start

```sh
docker compose up --build
```

Open <http://localhost:8090> and use the default development admin token:

```text
change-me
```

KVGo nodes are exposed at ports `8080`, `8081`, and `8082`. Change the token before exposing Flaggo outside your machine.

## Run against an existing KVGo cluster

```sh
export KVGO_ENDPOINTS=http://127.0.0.1:8080,http://127.0.0.1:8081,http://127.0.0.1:8082
export FLAGGO_ADMIN_TOKEN=replace-me
go run ./cmd/flaggo
```

The dashboard listens on <http://127.0.0.1:8090> by default.

## API

### Read an environment

```sh
curl http://127.0.0.1:8090/api/v1/projects/shop/environments/production \
  -H 'Authorization: Bearer replace-me'
```

### Create or update a flag

```sh
curl -X PUT \
  http://127.0.0.1:8090/api/v1/projects/shop/environments/production/flags/new-checkout \
  -H 'Authorization: Bearer replace-me' \
  -H 'Content-Type: application/json' \
  -d '{"description":"New checkout flow","enabled":true,"rollout":25}'
```

### Evaluate a flag

The evaluation endpoint is public so application clients do not need the administration token:

```sh
curl 'http://127.0.0.1:8090/api/v1/evaluate/shop/production/new-checkout?subject=user-42'
```

A subject is required for partial rollouts. The same subject receives a stable result while the flag configuration remains unchanged.

### Delete a flag

```sh
curl -X DELETE \
  http://127.0.0.1:8090/api/v1/projects/shop/environments/production/flags/new-checkout \
  -H 'Authorization: Bearer replace-me'
```

## Configuration

| Variable | Description | Default |
| --- | --- | --- |
| `FLAGGO_ADDR` | HTTP listen address | `127.0.0.1:8090` |
| `FLAGGO_ADMIN_TOKEN` | Admin API bearer token | empty |
| `KVGO_ENDPOINTS` | Comma-separated KVGo HTTP endpoints | local ports 8080–8082 |
| `KVGO_API_TOKEN` | Bearer token configured on KVGo | empty |

## Storage model

Flaggo does not implement another database. Each project/environment is encoded as one JSON document and stored under a KVGo key such as:

```text
flaggo:shop:production
```

Flaggo serializes local admin mutations and caches successfully committed documents. KVGo owns consensus, replication, WAL durability, snapshots, and recovery.

## Generate a large dataset

With KVGo running locally, generate 10,000 flags across 10 projects and four environments:

```sh
go run ./cmd/seed -projects 10 -environments 4 -flags 250
```

Generated projects are named `scale-01` through `scale-10`. The first four environments are `development`, `staging`, `production`, and `canary`. Use `-prefix`, `-workers`, and the count flags to customize the dataset.

The generator writes one complete document per environment, so the default dataset requires only 40 Raft commits rather than 10,000 individual writes.

## Development

```sh
make check
```

This runs formatting checks, unit tests, race detection, and `go vet`.

## Current scope

- One Flaggo administration instance should manage a given project/environment at a time because KVGo does not yet expose compare-and-swap transactions.
- Flaggo uses whole-environment JSON documents, which is appropriate for small and medium flag sets.
- Authentication is intentionally simple bearer authentication; deploy behind HTTPS or a trusted reverse proxy.
