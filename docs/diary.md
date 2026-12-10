## Done

- One binary: `go run ./tools/build` builds `dist/roost`, `-all` builds every platform. The version is embedded at build time.
- `roost serve` shows the welcome message, `roost version` shows the version.
- `roost.json` default: `listen`, `dataDir`, `apiKey`, `spaces` (only for spaces outside `dataDir`) and `cluster.join`.

## Decisions

- Roost depends on nothing else: no object storage, no external coordinator, no libraries. Storage, replication and consensus (Raft) are built in.
- Spaces are objects inside the one Roost process, each in its own goroutine, not separate processes.
- Roost runs on a single server or as a fleet, with the same code.

## Next steps

1. Storage engine for one space: in-memory data, an append-only log on disk, snapshots, crash recovery.
2. Space manager inside `serve`: wake a space on its first request, put idle spaces to sleep.
3. API inside `serve` with the key check (`Authorization: Bearer <key>`): `POST /spaces`, `GET /spaces`, and reads and writes per space (`/spaces/{name}/...`).
4. Simulation test setup: time, network and disk behind interfaces.
5. Raft for membership and the space directory, then replicating spaces between servers.
