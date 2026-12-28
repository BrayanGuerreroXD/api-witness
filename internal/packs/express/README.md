# Express pack

Reads Express 4 and 5 applications in JavaScript and TypeScript.

**Express gives less certainty than the other frameworks.** It declares no
types, no response shape and no status for invalid input, so this pack states
only what the code writes, and much of what a request body holds needs review.

## Reads

- Applications and routers, mounted across files with literal prefixes.
- zod and joi schemas, used by a validation middleware (celebrate included) or
  parsed in a handler.
- Loops over a list written in the source, when every path can be computed.
- `res.status` and `res.sendStatus` with literal values, and error middleware
  that chooses a status by class or by a literal status of the error.

## Does not read

Each of these becomes a gap: routes composed in loops or from configuration,
wildcard and optional paths, computed statuses, other validation libraries.

## Assumptions

- Middleware is taken as authentication by its name.
- A route registered under a condition is listed, with a gap.
- A path taken from a setting uses its literal default, with a gap.

## Real repositories (AC-RD-3)

The routes were compared with the route calls in the source. **None was compared
with a running application**: that means running third-party code, so AC-RD-3
is not yet met. kutt and the other three were also used to improve the pack, so
they are not unseen code any more.

| Repository | Commit | Listed | Cause of the difference |
|---|---|---|---|
| gothinkster/node-express-realworld-example-app | `30b68e1e88` | 20 of 20 | — |
| hagopj13/node-express-boilerplate | `179ae84efe` | 13 of 14 | `/docs` is mounted only in development: a gap |
| santiq/bulletproof-nodejs | `7ce1b4690c` | 6 of 6 | — |
| thedevs-network/kutt | `d29825d2ee` | 93 of 93 | the catch-all `*` route is not an operation |
