# Scenarios

A scenario is one YAML file, `<id>.scenario.yaml`: requests in order, values
taken from answers, and assertions. Its shape is
[schemas/scenario.v1.json](../schemas/scenario.v1.json), which editors can use
for completion.

```yaml
schema: apiwitness.scenario/v1
id: create-and-fetch
name: Create a user and fetch it
steps:
  - id: create-user
    operation: POST /api/users
    condition: success
    request:
      body: { name: Example User, email: "{{$randomEmail}}", role: MEMBER }
    extract:
      userId: body.id
    assert:
      - status: 201
        evidence: "outcome:POST /api/users:success:201"
  - id: delete-user
    operation: DELETE /api/users/{id}
    condition: success
    always: true
    request:
      path: { id: "{{userId}}" }
    assert:
      - status: 204
        evidence: "outcome:DELETE /api/users/{id}:success:204"
```

More examples are in [testdata/scenarios](../testdata/scenarios).

## Values

| Form | Meaning |
|---|---|
| `{{name}}` | Taken by an earlier step |
| `{{env.name}}` | From the environment of the run |
| `{{$uuid}}`, `{{$timestamp}}`, `{{$randomEmail}}`, `{{$randomInt}}` | New value each time |
| `vars:` at the top | A value used by several steps |

A step with `always: true` runs even after a failure, for cleanup. It is skipped
when a value it needs was never taken. Secrets are never written in a file.

## Evidence

An assertion cites the id of a fact, which `apiwitness show` prints. The fact
must be of the right kind, for the same operation and condition, with the same
value; a wrong citation is an error. Labels are never stored in the file: they
are computed when it is read.

| Assertion | Backed by |
|---|---|
| `status` | an outcome |
| `body` with `exists` or `type` | a response or schema field |
| `body` with `in` | an enum rule |
| `body` with `equals`, `header` | nothing: "Needs review" |
| `max_ms` | your own limit |

## Commands

```sh
apiwitness scenario new "Create user" --op "POST /api/users"
apiwitness scenario list
apiwitness scenario validate create-user
apiwitness run create-user --env local
apiwitness config set scenarios-dir ./scenarios --move
```

The folder is, in this order: `--scenarios-dir`, `APIWITNESS_SCENARIOS_DIR`, the
project setting, or `ApiWitness` under your user folder. You may put it in your
repository to version the files. `--move` moves all files and overwrites none;
`--keep` leaves them.
