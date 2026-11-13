# Use a server-owned Admin Dashboard read model

The comprehensive Admin Dashboard will use a dedicated read-only backend contract instead of composing many resource-list requests in the frontend. The endpoint accepts a reporting range and returns one permission-aware snapshot of business performance and live Operational Queues, with financial definitions calculated from authoritative Order and Payment data; this reduces data transfer and definition drift while making the dashboard contract an intentional backend-owned read model.

## Consequences

The response records its snapshot time and Asia/Dhaka range boundaries, and unauthorized sections are omitted rather than represented as zero or unavailable. Business-performance metrics succeed or fail together from one consistent database snapshot; each Operational Queue group may fail independently but must return an explicit unavailable state rather than a misleading zero. The dashboard contract is coupled to cross-domain read concerns, but transactional command ownership and existing resource APIs remain unchanged.
