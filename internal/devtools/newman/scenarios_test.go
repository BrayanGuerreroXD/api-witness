//go:build newman

package newman_test

// The scenarios written for this test, beside those of the fixtures.

// every exercises each kind of assertion, generated variables, typed values in
// a body and in a URL, and cleanup after a failed step.
const every = `schema: apiwitness.scenario/v1
id: every-assertion
name: Every assertion
vars:
  email: "{{$randomEmail}}"
  name: 'Quote " and \ backslash'
steps:
  - id: create
    operation: POST /api/users
    request:
      body: { name: "{{name}}", email: "{{email}}", role: MEMBER }
    extract: { userId: body.id, userName: body.name, role: body.role }
    assert:
      - status: 201
      - body: id
        type: integer
      - body: id
        exists: true
      - body: role
        type: string
      - header: Absent
        exists: false
      - body: name
        equals: "{{name}}"
      - body: email
        equals: "{{email}}"
      - body: role
        in: [ADMIN, MEMBER]
      - body: missing
        exists: false
      - header: Content-Type
        equals: application/json
      - max_ms: 20000
  - id: list
    operation: GET /api/users
    request:
      query: { page: 0, size: 5 }
    assert:
      - body: items
        type: array<ref:User>
      - body: items[0].id
        equals: "{{userId}}"
      - body: total
        equals: 1
  - id: update
    operation: PUT /api/users/{id}
    request:
      path: { id: "{{userId}}" }
      body: { name: "Hello {{userName}}", email: "{{email}}", role: "{{role}}" }
    assert:
      - body: id
        equals: "{{userId}}"
      - body: name
        equals: "Hello {{userName}}"
  - id: wrong
    operation: GET /api/users/{id}
    request:
      path: { id: "{{userId}}" }
    assert:
      - status: 418
  - id: not-reached
    operation: GET /api/users
    assert:
      - status: 200
  - id: cleanup
    operation: DELETE /api/users/{id}
    always: true
    request:
      path: { id: "{{userId}}" }
    assert:
      - status: 204
`

const missingExtraction = `schema: apiwitness.scenario/v1
id: missing-extraction
name: Missing extraction
steps:
  - id: create
    operation: POST /api/users
    request:
      body: { name: Example User, email: "{{$randomEmail}}", role: MEMBER }
    extract: { userId: body.id, token: body.token }
    assert:
      - status: 201
  - id: not-reached
    operation: GET /api/users
  - id: cleanup
    operation: DELETE /api/users/{id}
    always: true
    request:
      path: { id: "{{userId}}" }
    assert:
      - status: 204
`

const missingEnv = `schema: apiwitness.scenario/v1
id: missing-env
name: Missing environment value
steps:
  - id: list
    operation: GET /api/users
    request:
      headers: { X-Tenant: "{{env.tenant}}" }
  - id: not-reached
    operation: GET /api/users
  - id: cleanup
    operation: GET /api/users
    always: true
    request:
      query: { q: "{{env.tenant}}" }
`

const ownHeader = `schema: apiwitness.scenario/v1
id: own-header
name: Authorization of a step
steps:
  - id: list
    operation: GET /api/users
    request:
      headers: { authorization: "Bearer {{env.tenant}}" }
    assert:
      - status: 200
`

const encoded = `schema: apiwitness.scenario/v1
id: encoded
name: Values in a URL
steps:
  - id: create
    operation: POST /things
    extract: { id: body.id }
  - id: read
    operation: GET /things/{id}
    request:
      path: { id: "{{id}}" }
      query: { q: "{{id}}", e: "{{env.value}}" }
    assert:
      - status: 200
`
