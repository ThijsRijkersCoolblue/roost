<img src="docs/logo.svg" alt="Roost feather logo" width="191">

<hr/>

Roost is a small, distributed database that stores your data in many tiny databases called spaces. Each space lives in memory while it is in use, is saved to object storage when it is not, and can move freely between servers. The goal is a database that is easy to run, easy to reason about, and fast, where you always know where a piece of data lives and who is allowed to change it.

## Why this project exists

Most databases make you choose between two worlds. Caches like Redis are extremely fast because everything lives in memory, but your data must fit in RAM and the disk is only a backup. Databases like Postgres and MySQL keep data safely on disk, but every request becomes a network trip, and scaling them across many servers is hard work that usually needs a dedicated team.

Roost aims for the space in between, with simplicity as one of its main goals. It should feel as fast as a cache, while your data is as safe as in a real database and running it takes no more than starting a few servers and pointing them at a storage bucket. That is why Roost has no cluster manager, no consensus service and no central coordinator. Instead, data is split into small spaces, and every space has exactly one owner at a time.

## The core idea

Data in Roost is split into spaces. A space holds everything that belongs to one thing, such as one user, one team, one document or one chat room. Every space is a complete little database of its own, with its own tables and indexes.

A space is owned by exactly one server at a time. While it is active, its data lives in that server's memory, so reads never touch the disk. Every change is written to a log and copied to a second server before it is confirmed, then saved to object storage in the background.

When a space is no longer used, it is put to sleep and its memory is freed. A sleeping space costs almost nothing. When it is needed again, any server can wake it up by loading it from storage.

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

Roost is written in Go and ships as a single binary. You run one process on each machine, and all processes that point at the same storage bucket form one fleet. They find each other through that bucket, so adding a server is as simple as starting another process.

The storage bucket is the source of truth. It holds a snapshot of every space, the log of recent changes, and small ownership records. A server becomes the owner of a space by winning a conditional write on that space's ownership record, which guarantees that two servers can never change the same space at the same time. If a server dies, its ownership records expire and the other servers take over its spaces.

Roost uses its own storage engine instead of SQLite. Because spaces are small, each active space is kept fully in memory as plain maps and indexes, backed by an append-only log and periodic snapshots. This keeps the engine small, the log easy to replicate, and recovery as simple as loading a snapshot and replaying the log after it.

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

Roost is inspired by [celld](https://github.com/denoland/celld) from Deno, which runs Cloudflare Durable Objects on your own machines, and by Cloudflare Durable Objects themselves. The idea of many small spaces with one owner each, and of using a storage bucket as the source of truth without a separate coordinator, comes from these projects.

Roost takes a different path in one important way: it owns the whole implementation. It has its own API instead of following Cloudflare's, its own storage engine instead of SQLite, and its own log format. This keeps Roost independent of decisions made by other projects and lets every part be designed around spaces from the start.

## **Project status**

Roost is in the design phase. The rules for spaces, ownership and the storage engine are still being shaped, and nothing is stable yet.

## **Contributing**

The project is young and the design is still open. Ideas, questions and criticism of the ownership and durability rules are especially welcome, since getting those rules right is the most important part of the project.

## **License**

Roost is licensed under the Apache License 2.0. See [LICENSE](LICENSE) for details.
