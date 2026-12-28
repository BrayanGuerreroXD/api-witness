# Spring fixture coverage

Each row of the Spring table in spec 03 section 5, with the fixture and file
that exercise it. Paths are relative to the fixture root.

## Supported

| Table row | Fixture and file |
|---|---|
| `@RestController`, `@Controller` with `@ResponseBody` | users-mvc `web/UserController.java`; orders-webflux `api/StatsController.java` |
| Mapping annotations, several paths, `@RequestMapping(method=...)` | users-mvc `web/UserController.java`; edge-cases `api/CatalogController.java` |
| Class-level prefixes, constants from the project | users-mvc `web/UserController.java`; edge-cases `api/ApiPaths.java` |
| Path, query, header and body parameters | users-mvc `web/UserController.java`; orders-webflux `api/OrderController.java` |
| `Mono<T>`, `Flux<T>`, `ResponseEntity<T>` unwrapped | orders-webflux `api/OrderController.java`; ambiguous `OrderController.java` |
| Classes, records, enums, nested and generic DTOs | users-mvc `web/dto/`, `domain/Role.java`; edge-cases `model/` (Lombok `@Data`) |
| Generic response envelopes around lists, maps, arrays and wildcards | envelope `MenuController.java` |
| Test sources and test classes are not part of the API, nor implementations of it | test-code `src/test/`, `src/integrationTest/`, `src/main/.../ABTest.java` (real) |
| Several applications in one repository, shared library module | multi-app `admin/`, `portal/`, `common/` |
| Single `*` path segments as unnamed parameters; `**` stays a gap | routes-mappers `web/PetController.java` |
| Mappers found by `@MapperScan` or by a mapper XML namespace | routes-mappers `ClinicApplication.java`, `mapper/VisitMapper.xml` |
| Bean Validation, nested `@Valid` | users-mvc `web/dto/CreateUserRequest.java`, `AddressRequest.java`; ambiguous `CreateOrderRequest.java` |
| `ResponseEntity` status | orders-webflux `api/OrderController.java`; ambiguous `OrderController.java`, `ApiErrors.java` |
| `@ResponseStatus` (method and exception class) | users-mvc `web/UserController.java`; ambiguous `OrderNotFoundException.java`; orders-webflux `service/OrderLockedException.java` |
| `ResponseStatusException` | users-mvc `web/UserController.java` |
| `@ExceptionHandler`, `@ControllerAdvice` | users-mvc `web/ApiExceptionHandler.java`; ambiguous `ApiErrors.java` |
| Base path from `application.properties` and `application.yml` | orders-webflux `application.properties`; users-mvc `application.yml` |
| Calls through fields and constructor injection, one implementation | users-mvc `service/UserService.java`; edge-cases `api/CatalogController.java` (`@RequiredArgsConstructor`) |
| Presence of Spring Security | edge-cases `pom.xml`, `support/SecurityConfig.java` |
| A handler of the project replaces the status of a failed validation (override, catch-all, `handleExceptionInternal`, literal advice scope) | custom-errors `replaced/ReplacedErrors.java`, `catchall/CatchAllErrors.java` |
| Calls on an interface that a library implements | generated-api `web/FeaturedController.java` (`@Mapper`) |

## Becomes a gap

| Table row | Fixture and file | Expected reason |
|---|---|---|
| `RouterFunction` routes | orders-webflux `api/StatusRoutes.java` | `dynamic_route` |
| Mappings inherited from library interfaces | edge-cases `api/PingController.java` | `external_type` |
| Custom argument resolvers | edge-cases `api/TenantController.java` | `unsupported_syntax` |
| Types from libraries | edge-cases `api/BillingController.java` | `external_type` |
| Custom validators: recorded by name only | edge-cases `model/ItemDto.java` | `unsupported_syntax` |
| Status computed at runtime | edge-cases `api/QuoteController.java` | `unsupported_syntax` |
| Values that depend on the active profile | edge-cases `application-prod.yml` | `dynamic_route` |
| Several implementations | ambiguous `OrderController.java` | `multiple_implementations` |
| Which security rule applies to which route | edge-cases `support/SecurityConfig.java` | `unsupported_syntax` |
| Handler status computed at runtime: no outcome, not the default | custom-errors `computed/ComputedErrors.java` | `unsupported_syntax` |
| Mappings inherited from a generated interface | generated-api `web/PetController.java` | `generated_code` |
| Types of a configured code generator | generated-api `web/FeaturedController.java` | `generated_code` |

Also in edge-cases: a file with a syntax error (`support/LegacyFormatter.java`,
`parse_error`) and a build file with no detectable version (`pom.xml`).

## Conventions of `expected.json`

These are the readings the expectations rely on.

- `anchor` is a text that must appear on the cited line. It only checks the
  expectation itself; it is not the symbol of an evidence record.
- `path` and `line` point at the first evidence record. For a declared or rule
  fact that is the statement or its trigger: mapping annotation (operation and
  default status), status annotation or builder, `@Valid` line, field or record
  component name, constraint annotation, parameter.
- For a derived fact it is where the behaviour happens: the `throw` statement
  of an exception outcome, the call site of a call, the field of an enum
  constraint.
- A body parameter has the subject `body`, whatever the variable is called.
- Call ids are `call:<Type.method>:<Type.method>` with no operation, and only
  cover calls on injected project components.
- An exception with a handler or a status annotation has the condition
  `exception:<SimpleName>`. A `ResponseStatusException` or `ResponseEntity`
  status uses the named condition of its status, such as `not_found`.
- Security presence is one fact, `auth:application`, cited at the build
  dependency.
- Every rule of this pack depends on the version, so with none detected the
  default 200 and the 400 are `hypothesis`.
- A recorded-by-name item (custom validator, library return type) has both the
  fact and the gap. A status computed at runtime has a gap and no outcome.
- A profile-dependent context path is left out of the paths and reported once.
- Gap symbols are `Type`, `Type.method`, an annotation name or a property key;
  a parse error has none.
