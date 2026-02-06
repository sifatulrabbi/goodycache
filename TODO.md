# TODO

### Week 1 - Feb 6 - Feb 8, 2026

**Current Phase: Scaffold and figure out the MVP**

- [ ] Scaffold and figure out the MVP
- [ ] Build a "dumb" version of in memory caching and use that in a Go project (GET/SET/DEL actions)
- [ ] Make the in memory caching accessible through CLI (GET/SET/DEL actions)

### Up Next - no week is set

- [ ] ...
- [ ] ...

### Icebox (ideas, not commitments)

- In memory caching.
- Distributed caching.
  - Ability for the writing service to know if the entire caching network has the data synced or not. Something like:

    ```go
    isDone, err := goodyCache.Set(id, data)
    go func() {
      <- isDone.local
      fmt.Println("Cache is done saving locally")
    }()
    go func() {
      <- isDone.network
      fmt.Println("Cache is done saving across the network")
    }()

    // Same for deleting as well
    isDone, err := goodyCache.Del(id)
    ```

- Persisted cache backups for preventing data loss. Both for local caching and network wide caching\*.
- Auto invalidation of the cached data based on the usage pattern.
- Metrics on the cache and the health status of the entire distributed network + local cache node.
