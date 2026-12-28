# OpenAPI comparison

An OpenAPI file is never required and never overrides the code. You can compare
one with what the code says. Versions 3.0 and 3.1, JSON or YAML, from a local
file; references to other servers are not fetched and are reported.

```sh
apiwitness contract compare openapi.yaml
apiwitness contract compare --base-path /api/v1
apiwitness contract remove
```

`compare` keeps the contract with the project. `--base-path` and
`--strip-base-path` align its paths with those of the code. The same comparison
is in the desktop app (**API description**) and the MCP tool `compare_contract`.

With `testdata/openapi/contradictory.yaml` against the `users-mvc` fixture:

```text
Operations: 5 in both, 0 only in code, 1 only in the contract
Facts: 10 different, 45 matching, 0 only in code, 1 only in the contract

  constraint:CreateUserRequest.name:size: args
    code: rule=size max=100 min=2
      at: src/main/java/com/example/users/web/dto/CreateUserRequest.java:12
    contract: rule=size max=50 min=2
      at: contradictory.yaml /components/schemas/NewUser/properties/name
```

Operations are matched by method and path; parameter names need not match. A gap
next to a difference is shown with it, because the reader may have missed
something.
