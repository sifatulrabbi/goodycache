# What is distributed caching?

**Date:** 2026-02-06  
**Context:** Learning the concept of distributed caching.

## Findings

### Different types of caching

Caching can be broadly categorized into two types: local caching and distributed caching.

- Local caching refers to storing data on a single machine or within a single application. It’s commonly used in scenarios where data retrieval **is limited to one machine** or where the volume of data is relatively small. Examples of local caching include browser caches or application-level caches.
- Distributed caching involves storing data across multiple machines or nodes, often in a network. This type of caching is essential for applications that need to scale across multiple servers or are distributed geographically. Distributed caching ensures that data is available **close to where it’s needed**, even if the original data source is remote or under heavy load.

### Tight coupling matters for caching

To make caching useful we need to keep the caching close to the server that's service the cached data. If a server needs to access the cached data using a network round trip than this add latency and defeats the benefits of having cached data. To remove this latency each server should have their own caching layer that **are in sync**. Creating the concept of distributed caching where all the servers with the caching nodes will have their cache in sync to ensure all the cached data for all the server notes are up-to-date.

### Problems with the distributed caching

- One of the obvious problem in building a distributed caching service is that how do we ensure idempotency and accuracy of the data. For example I'll use an E-commerce SaaS to explain the issue. Let's assume the E-commerce SaaS has 5 distributed server nodes across the globe. Now 3 of the nodes are receiving a request to purchase the same product at the same time whilst the available stock for the product is 2. This means one of the users should not be able to purchase the product. In distributed caching if we only sync the data periodically we'll lose the ability to provide the right feedback to the users when they are purchasing the products. Thus when a data updates in the platform the updates needs to be synced across all the caching nodes simultaneously else we reduce the accuracy of our system.

  Also, for problems like those only relying on the caching layer to handle all of it might not be the ideal approach. The application layer should also incorporate some checks that would during placing an order bypass the cache and actually verify the stock existence of the product before confirming the purchase solely based on the caching itself.

- Another problem could be over duplication of the data. Some data may never need to exist in other nodes that the one that is connected to the server due to various reasons like region difference, application structure, etc. So a distributed caching solution needs to implement proper data partitioning and data replication strategies.
- Cached data should be timely and properly invalidated. The caching nodes are not dump yards thus a periodic check for state/cold cache and removing them to free up space for new cache to come in is crucial.
- Cold starts, if for a sever incident the entire system goes offline including the cached nodes upon restart the entire network of servers are now cache-less thus they now have to rebuild their caches over time as the users start using the services again. This could potentially affect the performance of the service/SaaS causing sudden performance issues. A caching service can also incorporate persisting solutions to load up caches after a sudden restart.

## Why It Matters

- **Reduced latency and scalability:** As the users of a service grows especially internet based services (E-commerce websites, SaaS, Video streaming services, etc) having caching near their server nodes that are distributed across the glob is essential
- **Tolerance for node failure:** If multiple servers are online serving the exactly same data then once a caching node fails to serve the data there's always another node that can swap with the failed node and keep serving maybe with some added latency but the entire system would not fail.

## References (optional)

- [Redis blog post on Distributed Caching](https://redis.io/glossary/distributed-caching/)
