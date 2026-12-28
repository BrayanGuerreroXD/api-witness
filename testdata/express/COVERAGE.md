# Express fixture coverage

Each row of the Express table in spec 03 section 5, and each rule RD-11 to
RD-17, with the fixture and file that exercise it. Paths are relative to the
fixture root. users-api is TypeScript with ES modules and Express 5; loose is
JavaScript with CommonJS and Express 4.

## Supported

| Table row | Fixture and file |
|---|---|
| `app` and `Router` methods | users-api `src/routes/users.ts`; loose `routes/` |
| `router.route(path).get().post()`, chained verbs | loose `routes/notes.js` |
| `app.use` with a literal prefix, or a constant | users-api `src/app.ts`, `src/routes/index.ts`; loose `index.js` |
| Routers across files, default and named exports, `require` aliases | users-api `src/routes/`; loose `index.js`, `routes/tags.js` |
| zod schemas used by a validation middleware | users-api `src/validate.ts`, `src/schemas.ts` |
| zod schemas parsed in the handler | users-api `src/routes/users.ts` (`updateUser`) |
| joi schemas used by a middleware and in the handler | loose `middleware/validate.js`, `routes/tags.js` |
| Routes built in a loop over a written list: listed | loose `routes/reports.js` (`periods`) |
| `res.status(n)`, `res.sendStatus(n)` with literals | users-api `src/routes/users.ts`; loose `routes/` |
| Error middleware with literal status per error class | users-api `src/errors.ts` |

## Becomes a gap

| Table row | Fixture and file | Expected reason |
|---|---|---|
| Routes built in loops over a list that is only known at run time | loose `routes/reports.js` (`REPORTS`) | `dynamic_route` |
| Prefix from configuration, literal default: listed, with a gap | loose `index.js`, `config.js` (`BASE_PATH`) | `dynamic_route` |
| Prefix from configuration, no literal default: not listed | loose `index.js` (`ADMIN_PREFIX`) | `dynamic_route` |
| A body with no schema: fields read are hypotheses | loose `routes/notes.js` | `unsupported_syntax` |
| Status from a variable | loose `routes/reports.js` (`syncReports`) | `unsupported_syntax` |
| Status from error middleware | loose `middleware/errors.js` | `unsupported_syntax` |

Also in loose: a file with a syntax error (`support/legacy.js`, `parse_error`)
that nothing requires.

## All packs

| Rule | Fixture and file |
|---|---|
| RD-11 override of the default status | users-api `src/routes/users.ts` (201, 204); loose `routes/reports.js` (computed: gap, no 200) |
| RD-12 project whose operations cannot be read | Not exercised: every fixture lists operations. Needs a pack test |
| RD-13 test code | users-api `src/routes/users.test.ts` |
| RD-14 library boundaries | loose `routes/notes.js` (`crypto`, `Map`); both `express.json()` |
| RD-15 unrecordable fact | Not exercised: no source produces one on purpose. Needs a pack test |
| RD-16 two applications | Not exercised by these fixtures; see the NestJS monorepo |
| RD-17 literal default of a setting | loose `config.js` (`BASE_PATH`) |

## Conventions of `expected.json`

The conventions of the Spring fixtures apply. These are the Express readings.

Routes and parameters

- An operation is cited at the line that names the verb; `router.route('/')`
  is that line for each verb chained on it on the same line.
- A path, query or body parameter is cited where the route names it or the
  handler first reads it. A body validated by a middleware is cited at the
  route line.

Status

- A response with no status is 200, a framework rule cited at the `res.json`
  call. There is no rule for invalid input.
- A literal status takes the named condition of its status, is `declared`, and
  is cited at its line.
- A schema failure that reaches a status in an error middleware or a validation
  middleware is `invalid_input` and `derived`: cited at the `parse` call that
  throws, or at the `res.status` of the validation middleware.
- A thrown project error mapped by the error middleware is
  `exception:<ClassName>`, `derived`, cited at the `throw`.

Schemas

- A schema is named after its variable (`createUserSchema`). Enum values taken
  from a second schema make a `derived` constraint.
- Constraints: `min` and `max` on a string are `min_length` and `max_length`,
  `email()` is `email`, `valid()` and `z.enum` are `enum`.
- Express declares no response shape, so there is no `response_schema`.
- A field read from a body without a schema has the id
  `schema_field:<operation>:body.<name>`, origin `hypothesis` and
  `proposed_by: reader`. It has no evidence, so no `path`, `line` or `anchor`.
  Each handler that does this also has one gap.

Symbols

- A handler is its function name; a method is `Class.method`, whatever the
  instance is called.
- Gap symbols are a function, the setting name, or the registering call
  (`router.get`) for a loop; a parse error has none.

## Running the fixtures

Both projects were installed and started outside the repository. users-api
registers exactly the listed operations. loose also registers
`DELETE /internal/cache`
(prefix with no literal default).
