# Roost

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

const owner = await team.get("members", "dbuser")
const all = await team.scan("members")      // only this team's data
