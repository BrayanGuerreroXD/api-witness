# NestJS pack

Reads NestJS 7 to 11 applications in TypeScript. The capability list is in
`capabilities.go`.

## Real repositories (AC-RD-3)

The routes were compared with the source and, for immich, with the OpenAPI file
the project publishes. **None was compared with a running application**: that
means running third-party code, so AC-RD-3 is not yet met.

| Repository | Commit | Listed | Cause of the difference |
|---|---|---|---|
| lujakob/nestjs-realworld-example-app | `c1c2cc4e44` | 21 of 21 | — |
| brocoders/nestjs-boilerplate | `9620f159ee` | 20 of 24 | 4 are registered under a condition: a gap |
| immich-app/immich | `9fb8ce76f5` | 321 of 332 | all 303 published operations are listed |
| ghostfolio/ghostfolio | `9da10c5351` | 154 | not counted route by route |
