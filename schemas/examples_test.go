package schemas_test

// The documents below are the examples of specs 04 section 3 and 05 section 2.

const scenarioExample = `
schema: apiwitness.scenario/v1
id: register-and-fetch-user
name: Register a user and fetch it
purpose: The id returned on creation can be used to read the user.
created_by: agent:claude-code
steps:
  - id: create-user
    operation: POST /api/users
    condition: success
    request:
      body:
        name: Example User
        email: "{{$randomEmail}}"
    extract:
      userId: body.id
    assert:
      - status: 201
        evidence: "outcome:POST /api/users:success:201"
      - body: id
        exists: true
        evidence: "response_schema:POST /api/users:success"

  - id: fetch-user
    operation: GET /api/users/{id}
    condition: success
    request:
      path: { id: "{{userId}}" }
    assert:
      - status: 200

  - id: delete-user
    operation: DELETE /api/users/{id}
    always: true
    request:
      path: { id: "{{userId}}" }
`

const traceExample = `
gap_id: gap-7f3a
conclusion:
  kind: outcome
  operation: POST /orders
  condition: exception:OutOfStockException
  status: 409
steps:
  - from: OrderController.create
    to: StandardOrderService.create
    relation: calls
    cite: { path: src/main/java/shop/StandardOrderService.java, lines: [14, 16], quote: "@Primary\n@Service\npublic class StandardOrderService" }
  - from: StandardOrderService.create
    to: OutOfStockException
    relation: throws
    cite: { path: src/main/java/shop/StandardOrderService.java, lines: [52, 52], quote: "throw new OutOfStockException(item);" }
  - from: OutOfStockException
    to: ApiErrors.outOfStock
    relation: handled_by
    cite: { path: src/main/java/shop/ApiErrors.java, lines: [31, 33], quote: "..." }
assumptions:
  - "The profile that activates PremiumOrderService is off."
`
