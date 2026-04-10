# Devlog

## Sat, Feb 7, 2026 — Scaffolding and figuring out the MVP

[TODO]

---

## Fri, Feb 6, 2026 — Scaffolding and figuring out the MVP

**Duration:** ~1h

**What I did:**

- Setup the repo and the structure for logging my progress.
- Read a blog post on distributed caching.
- Learned about caching.
- Brainstormed about the MVP and what this package should include.

**Key decision:**

Listed the things I'd include in this package. Here are the things that this project would server:

- In memory caching
- Distributed caching
- Persistence of the cached data
- Auto invalidation of the cached data
- Metrics on the cache and the health status of the entire distributed network + local cache node

**Where I stopped:**

- Was reading the [blog post from Redis](https://redis.io/glossary/distributed-caching/). The section title was "Implementing distributed caching".

**Next session pick up:**

- Next I'll finish reading the blog and getting ideas around caching.
- Learn a bit more about how distributed caching would actually work how the sync would work etc.
- Afterwards, I will start handling the Todos of week 1.

**Open questions:**

- How we'd perform the sync across all the nodes of a network. However I think first I will just implement the in-memory local caching before jumping in to the distributed caching solution.
- How would the distributed-caching be managed? Should I use some kind of service or server how would it work?

## Fri, Apr 10, 2026 — Working on the in memory caching

**Duration: ~1h**

**What I did:**

- Added tests for the codec that tests the codec for maps, structs, and nils
- Found out that the not exported fields from a struct will simply vanish during the codec processing

**Key decisions:**

**Where I stopped:**

- Need to figure out how else can I handle the distribution of the structs and nils
- Or if should mention that the goodycache can't handle not exported fields during caching

**Next session pick up:**

- Figure out the cache storage + distribution logic

**Open questions:**
