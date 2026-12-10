<img src="docs/logo.svg" alt="Roost feather logo" width="191">

<hr/>

Roost is a small, distributed database that stores your data in many tiny databases called spaces. Each space lives in memory while it is in use, is kept on disk on several servers when it is not, and can move freely between servers. The goal is a database that is easy to run, easy to reason about, and fast, where you always know where a piece of data lives and who is allowed to change it.

## Why this project exists

Most databases make you choose between two worlds. Caches like Redis are extremely fast because everything lives in memory, but your data must fit in RAM and the disk is only a backup. Databases like Postgres and MySQL keep data safely on disk, but every request becomes a network trip, and scaling them across many servers is hard work that usually needs a dedicated team.

Roost aims for the space in between, with simplicity as one of its main goals. It should feel as fast as a cache, while your data is as safe as in a real database and running it takes no more than starting the same binary on one server, or on a few. Roost needs no other services: no object storage, no cluster manager and no separate coordinator. Storage, replication and agreement between servers are all built into Roost itself. Data is split into small spaces, and every space has exactly one owner at a time.

## The core idea

Data in Roost is split into spaces. A space holds everything that belongs to one thing, such as one user, one team, one document or one chat room. Every space is a complete little database of its own, with its own tables and indexes.

A space is owned by exactly one server at a time. While it is active, its data lives in that server's memory, so reads never touch the disk. Every change is written to the owner's log and copied to the other servers that hold the space, and it is confirmed once a majority of them have it safely on disk.

When a space is no longer used, it is put to sleep and its memory is freed. A sleeping space is just a few files on disk and costs almost nothing. When it is needed again, its owner loads it back into memory, and if that server is gone, one of the servers holding a copy takes over.

```js
const team = db.space("team-maintainers")   // the space for one team

await team.put("members", "dbuser", {       // stored in team-maintainers
  name: "dbuser",
  role: "owner",
})

const all = await team.scan("members")       // only this team's data
```
There is no shared table that every request fights over. A busy team never slows down another team, and the lifetime and location of every piece of data is visible in how you name your spaces.

## How Roost is built

Roost is written in Go and ships as a single binary with no outside dependencies. You run one process on each machine, and the processes find each other and form one fleet. Adding a server is as simple as starting another process and pointing it at any server that is already running.

Roost also runs on a single server. This uses the same code as a fleet of one: that server owns every space and keeps them on its own disk. It is the easiest way to start, with one catch: there is no second copy, so the data is only as safe as that server's disk. When you need more safety or capacity, you add servers and Roost starts placing copies of your spaces on them.

In a fleet, a small group of servers keeps track of which servers exist and which server owns each space. They agree on this using Raft, a consensus protocol that is built into Roost rather than run as a separate service. Every space is stored on a few servers, and its owner copies each change to the others before it is confirmed. Every change of ownership gets a new epoch number, and servers reject writes from an owner with an old epoch, so two servers can never change the same space at the same time. If a server dies, the fleet notices and hands its spaces to servers that already hold a copy.

Roost has its own storage engine. Because spaces are small, each active space is kept fully in memory as plain maps and indexes, backed by an append-only log and periodic snapshots. This keeps the engine small, the log easy to replicate, and recovery as simple as loading a snapshot and replaying the log after it.

Because Roost includes its own consensus and replication, correctness matters more than anything else. Time, network and disk are hidden behind small interfaces, so the whole fleet can run in a simulator that drops and reorders messages, crashes servers and damages disks, and every failure can be replayed from a single seed.

## Building and running

You need Go 1.27 or newer. The build tool produces a static binary in `dist/`.

```sh
go run ./tools/build        # build dist/roost for this machine
go run ./tools/build -all   # build for darwin and linux, amd64 and arm64
```

Then run it:

```sh
./dist/roost serve     # start Roost
./dist/roost version   # print the version
./dist/roost stop      # stop running Roost instances
```

Settings will live in `~/roost.json`: the address to listen on, the data directory, the API key and the servers to join. The defaults are in [etc/default.json](etc/default.json). Right now `serve` only prints a welcome message. The storage engine, the API and clustering come next.

## Using Roost from web apps

Roost is built for web apps first. The official client is planned on npm first and should works in Node.js, Bun, Deno and edge runtimes, with TypeScript types included.

```sh
npm install roost
```

```js
import { connect } from "roost"

const db = connect("https://roost.internal")
```

## **Inspiration**

Roost is inspired by [celld](https://github.com/denoland/celld) from Deno, which runs Cloudflare Durable Objects on your own machines, and by Cloudflare Durable Objects themselves. The idea of many small spaces with one owner each comes from these projects.

Roost takes a different path in one important way: it owns the whole implementation. It has its own API instead of following Cloudflare's, its own storage engine and log format instead of building on SQLite like Durable Objects, and its own replication and consensus instead of relying on object storage or an external coordinator. This keeps Roost independent of other projects and services and lets every part be designed around spaces from the start.

## **Project status**

Roost is in the design phase. The rules for spaces, ownership and the storage engine are still being shaped, and nothing is stable yet.

## **Contributing**

The project is young and the design is still open. Ideas, questions and criticism of the ownership and durability rules are especially welcome, since getting those rules right is the most important part of the project.

## **License**

Roost is licensed under the Apache License 2.0. See [LICENSE](LICENSE) for details.
