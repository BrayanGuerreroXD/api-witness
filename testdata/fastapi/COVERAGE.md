# FastAPI fixture coverage

Each row of the FastAPI table in spec 03 section 5, with the fixture and file
that exercise it. Paths are relative to the fixture root.

## Supported

| Table row | Fixture and file |
|---|---|
| `FastAPI`, `APIRouter`, `include_router` with prefixes | users-api `app/main.py`, `app/routers/users.py`; orders-api `app/routers/__init__.py` (re-exports) |
| Several decorators on one function; `add_api_route` with literals | orders-api `app/routers/status.py`; edge-cases `app/routers/catalog.py` |
| Pydantic models, `Field`, `Annotated`, enums, optional fields, nested and generic models | users-api `app/schemas.py`; orders-api `app/schemas.py` |
| `response_model`, return annotations, `status_code` | users-api `app/routers/users.py`; orders-api `app/routers/orders.py` |
| `HTTPException`, `exception_handler` | users-api `app/routers/users.py`, `app/main.py`; orders-api `app/service.py` (raised in a called function) |
| `Depends` with functions from the project | users-api `app/service.py` (provider); orders-api `app/security.py` |
| Security helpers, `dependencies=[...]` on a router | orders-api `app/security.py`, `app/routers/orders.py` |

## Becomes a gap

| Table row | Fixture and file | Expected reason |
|---|---|---|
| Routers registered in loops | edge-cases `app/main.py` | `dynamic_route` |
| Routes built dynamically: prefix or path from settings with no literal default | edge-cases `app/main.py` | `dynamic_route` |
| Path from a setting with a literal default: listed, with a gap | edge-cases `app/settings.py`, `app/routers/catalog.py` | `dynamic_route` |
| Custom validators: recorded by name only | edge-cases `app/schemas.py` | `unsupported_syntax` |
| Status computed at runtime | edge-cases `app/routers/quotes.py` | `unsupported_syntax` |
| Dependencies from libraries | edge-cases `app/routers/billing.py` | `external_type` |
| Models from libraries | edge-cases `app/routers/billing.py` | `external_type` |

Also in edge-cases: a file with a syntax error (`app/support/legacy.py`,
`parse_error`) and a manifest with no detectable version (`pyproject.toml`).
users-api pins the version in `pyproject.toml`, orders-api in
`requirements.txt`.

## Security classes

custom-errors `app/orders.py`: a route behind `HTTPBearer` on a pinned version
answers 403. orders-api merges the 401 of `OAuth2PasswordBearer` with the one
the project raises.

## Replaced exception handlers

custom-errors `app/main.py` replaces the 422 with a readable status (`derived`,
cited at the body parameter) and registers a handler through the constructor.
Its mounted application `app/legacy.py` replaces it with a computed status
(`unsupported_syntax` gap, symbol `RequestValidationError`, no outcome) and keeps
the status of `HTTPException`.

## Conventions of `expected.json`

The conventions of the Spring fixtures apply. These are the Python readings.

Validation and status

- `invalid_input` 422 is a framework rule of every operation that has an input
  FastAPI can reject: a body, a parameter that is not a plain `str`, a
  constrained parameter or a required query or header parameter. A plain `str`
  path parameter and a security header do not count. The trigger line is the
  body parameter, or else the first parameter that can be rejected.
- The default 200 is a framework rule cited at the decorator or the
  `add_api_route` call. An explicit `status_code` is `declared`.
- With no detectable version the 200 and the 422 are `hypothesis`.
- A status computed at runtime has a gap and no outcome for that status. The
  422 of the same operation stays.

Exceptions

- `HTTPException` uses the named condition of its status, such as `not_found`
  or `unauthenticated`. A custom exception with an `exception_handler` is
  `exception:<ClassName>`.
- Raised in the handler itself it is `declared`; raised in a called function or
  dependency it is `derived`. Both are cited at the `raise`.

Security

- `auth:<operation>:bearer` is one fact per protected operation, cited where
  the operation or its router attaches the dependency. It is `derived` when a
  project function links that line to the security scheme.
- A security class that refuses a request without credentials gives an
  `unauthenticated` framework rule cited where the dependency is attached: 401
  for `HTTPBasic` and the OAuth2 bearer flows, and for the other classes 403
  before FastAPI 0.122.0 and 401 from it on (`hypothesis` when the version is
  only a lower bound below it). It is left out with `auto_error=False` or a
  subclass that answers itself, and follows a replaced `HTTPException` handler.
  When project code also raises that status, the fact is `derived` and cites
  the `raise`. A security dependency
  adds no parameter.

Symbols and facts

- A function is named by its bare name, a method by `Class.method`; modules are
  not part of symbols.
- Calls cover calls from a handler or a component to a project function or to a
  method of an injected project object. `Depends` providers, class
  construction and library functions are not calls.
- A header parameter has the name sent on the wire (`x-request-id`).
- A constraint is named after its keyword: `min_length`, `max_length`,
  `pattern`, `min` (`ge`), `max` (`le`), `positive` (`gt=0`), `email`
  (`EmailStr`), `enum`. A required field has no `not_null` constraint.
- A parameter constraint has the subject `query.<name>` and its operation.
- A generic model is named `PageResponse<UserResponse>`.
- A custom validator has the function name as the rule, plus a gap. A library
  response model has both the fact and the gap.
- A prefix, path or status read from a setting with a literal default uses the
  default: the line of the default is in the `parts` of the evidence, and one
  `dynamic_route` gap per setting, symbol `settings.<name>`, says that the
  environment can change it. Test files declare no operation.
- Routes whose path or prefix cannot be read, and routes of routers registered
  in a loop, are not listed as operations; the gap reports them.
- Gap symbols are a function, `Class.method`, the settings attribute that is
  not readable, or `include_router` for a loop; a parse error has none.
