# NestJS fixture coverage

Each row of the NestJS table in spec 03 section 5, and each rule RD-11 to
RD-17, with the fixture and file that exercise it. Paths are relative to the
fixture root.

## Supported

| Table row | Fixture and file |
|---|---|
| `@Controller`, route decorators | users-api `src/users/user.controller.ts`; no-pipe `apps/shop/src/orders/orders.controller.ts` |
| `setGlobalPrefix` with a literal | users-api `src/main.ts`; no-pipe `apps/admin/src/main.ts` |
| Literal URI versions, on a controller and on a method | no-pipe `apps/shop/src/main.ts`, `orders/orders.controller.ts` |
| DTO classes with class-validator, `@Type`, nested DTO, enum, optional field | users-api `src/users/dto/` |
| `PartialType`, `OmitType` | users-api `src/users/dto/update-user.request.ts` |
| `PickType` | no-pipe `apps/shop/src/orders/dto/update-quantity.request.ts` |
| `@HttpCode` | users-api `src/users/user.controller.ts`; no-pipe `orders/orders.controller.ts` |
| Built-in HTTP exceptions, in a handler and in a provider | users-api `user.controller.ts`, `user.service.ts`; no-pipe `orders/orders.service.ts` |
| Exception filters | no-pipe `orders/order-locked.filter.ts`, `orders/gone.filter.ts` |
| Constructor injection of project providers | users-api `user.controller.ts`, `user.service.ts`; no-pipe `orders/orders.controller.ts` |
| Guards by name | no-pipe `apps/shop/src/common/api-key.guard.ts` |
| Global `ValidationPipe`, 400 | users-api `src/main.ts` |
| `ValidationPipe` on one route, 400 | no-pipe `orders/orders.controller.ts` (`create`) |
| No `ValidationPipe`: no 400 | no-pipe `apps/admin/src/operator.controller.ts`; `orders/orders.controller.ts` (`update`) |

## Becomes a gap

| Table row | Fixture and file | Expected reason |
|---|---|---|
| Prefix set dynamically, literal default: listed, with a gap | no-pipe `apps/shop/src/main.ts` | `dynamic_route` |
| Version set dynamically, no default: not listed | no-pipe `apps/shop/src/reports/reports.controller.ts` | `dynamic_route` |
| Mapped types beyond `PartialType`, `PickType`, `OmitType` | no-pipe `apps/shop/src/payments/dto/payment.request.ts` | `external_type` |
| Custom filter with computed status | no-pipe `apps/shop/src/payments/payment.filter.ts` | `unsupported_syntax` |
| Dynamic modules | no-pipe `apps/shop/src/exports/export.module.ts` | `dynamic_dispatch` |

## All packs

| Rule | Fixture and file |
|---|---|
| RD-11 override with a readable status | no-pipe `orders.controller.ts` (`errorHttpStatusCode`, derived 422; `@HttpCode`), `gone.filter.ts` (404 becomes 410) |
| RD-11 override with no readable status | no-pipe `payments/payment.filter.ts` |
| RD-12 project whose operations cannot be read | Not exercised: every fixture lists operations. Needs a pack test |
| RD-13 test code | no-pipe `apps/shop/src/orders/orders.controller.spec.ts`, `apps/shop/test/shop.e2e-spec.ts` |
| RD-14 library boundaries | users-api `user.repository.ts` (`Map`); no-pipe `shop.module.ts` (`ConfigModule.forRoot`), `CanActivate`, `ExceptionFilter` |
| RD-15 unrecordable fact | Not exercised: no source produces one on purpose. Needs a pack test |
| RD-16 two applications | no-pipe `apps/admin`, `apps/shop`: both declare `GET /api/health` |
| RD-17 literal default of a setting | no-pipe `apps/shop/src/main.ts` (`API_PREFIX`) |

## Conventions of `expected.json`

The conventions of the Spring fixtures apply. These are the NestJS readings.

Operations and status

- The default is 201 for `@Post` and 200 otherwise, a framework rule cited at
  the route decorator. `@HttpCode` is `declared` and cited at its line.
- `invalid_input` 400 is a framework rule of an operation with a `@Body` of a
  project class, when a `ValidationPipe` reaches it. It is cited where the pipe
  is applied: `useGlobalPipes` or `@UsePipes`. Primitive `@Query` and `@Param`
  values are not validated, so they add no 400.
- `errorHttpStatusCode` replaces that 400 with a `derived` outcome, cited at the
  option.
- A path parameter is `path.<name>`, written `{name}` in the path; a header has
  the name sent on the wire.

Exceptions and filters

- A built-in HTTP exception uses the named condition of its status, such as
  `not_found` or `conflict`. It is `declared` when thrown in the handler and
  `derived` when thrown in a provider; both are cited at the `throw`.
- A project exception mapped by a filter, and a built-in exception whose status
  a filter changes, are `exception:<ClassName>`, `derived`, cited at the
  `throw`. The replaced status is not listed for that operation.
- A filter with a computed status has a gap with symbol `Filter.catch` and no
  outcome.

Schemas

- A field or constraint reached through `PartialType`, `OmitType` or `PickType`
  is `derived` and cited in the base class. The `IsOptional` that `PartialType`
  adds is not a constraint fact.
- Constraints: `IsNotEmpty` is `not_empty` (blanks pass it), `IsEmail` `email`,
  `MinLength` `min_length`, `MaxLength` `max_length`, `ArrayMinSize`
  `min_length`, `Min` `min`, `Max` `max`, `IsEnum` and enum types `enum`.
  `IsString`, `IsInt` and `IsArray` state the type only.
- Constraints belong to the schema, so a DTO that no pipe validates still has
  them; only the 400 is missing.
- A parameter typed with an enum has no constraint fact.
- Every declared return type that is not `void` gives a `response_schema`.

Security, gaps and applications

- A guard is recorded by name: one `auth:<operation>:<Guard>` fact, cited at
  `@UseGuards`. What the guard answers is not read, so there is no 401 or 403
  and no gap.
- Gap symbols are the setting name (`API_PREFIX`, `REPORT_VERSION`), the mapped
  type (`IntersectionType`), `Class.method`, or the module folder.
- With two applications, the first by module folder keeps a shared operation.
  The other gets an `unsupported_syntax` gap whose symbol is its folder, cited
  in its `main.ts`, as the Spring pack does.

## Running the fixtures

Both projects were installed and started outside the repository. The registered
routes are the listed operations plus, in no-pipe: `GET /api/reports` (version
unreadable from source) and the second `GET /api/health` (RD-16). The running
guard answers 403, which no fact states.
