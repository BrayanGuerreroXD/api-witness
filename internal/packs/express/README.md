# Express pack

Reads Express 4 and 5 applications in JavaScript and TypeScript.

**Express gives less certainty than the other frameworks.** It declares no
types, no response shape and no status for invalid input, so this pack states
only what the code writes, and much of what a request body holds needs review.

## Reads

- Applications and routers, mounted across files with literal prefixes.
- zod and joi schemas, used by a validation middleware (celebrate included) or
  parsed in a handler.
- Route tables: a loop over a list written in the source whose paths are taken
  from its items.
- `res.status` and `res.sendStatus` with literal values, and error middleware
  that chooses a status by class or by a literal status of the error.

## Does not read

Each of these becomes a gap: routes composed in loops or from configuration,
wildcard and optional paths, computed statuses, other validation libraries.

## Assumptions

- Middleware is taken as authentication by its name.
- A route registered under a condition is listed, with a gap.
- A path taken from a setting uses its literal default, with a gap.
