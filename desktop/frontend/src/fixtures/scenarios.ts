/* Scenarios over the users API, as GetScenario would return them. */
import type { ScenarioView } from "../api/types-scenarios";

const create = "POST /api/users";
const remove = "DELETE /api/users/{id}";
const created = `outcome:${create}:success:201`;
const duplicate = `outcome:${create}:exception:DuplicateEmailException:409`;

const registerYaml = `schema: apiwitness.scenario/v1
id: register-and-fetch-user
name: Register a user and fetch it
purpose: The id returned on creation can be used to read the user.
steps:
  - id: create-user
    operation: POST /api/users
    condition: success
    request:
      body:
        name: Example User
        email: "{{$randomEmail}}"
        role: MEMBER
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
        evidence: "outcome:GET /api/users/{id}:success:200"
      - body: name
        equals: Example User
      - max_ms: 500

  - id: delete-user
    operation: DELETE /api/users/{id}
    always: true
    request:
      path: { id: "{{userId}}" }
    assert:
      - status: 204
        evidence: "outcome:DELETE /api/users/{id}:success:204"
`;

const duplicateYaml = `schema: apiwitness.scenario/v1
id: reject-duplicate-email
name: Reject a duplicate email
purpose: Registering the same email twice is refused.
created_by: agent:claude-code
vars:
  email: "{{$randomEmail}}"
steps:
  - id: create-user
    operation: POST /api/users
    condition: success
    request:
      body: { name: First User, email: "{{email}}", role: MEMBER }
    extract:
      userId: body.id
    assert:
      - status: 201
        evidence: "outcome:POST /api/users:success:201"

  - id: register-again
    operation: POST /api/users
    condition: exception:DuplicateEmailException
    request:
      body: { name: Second User, email: "{{email}}", role: MEMBER }
    assert:
      - status: 409
        evidence: "outcome:POST /api/users:exception:DuplicateEmailException:409"
      - header: Content-Type

  - id: delete-user
    operation: DELETE /api/users/{id}
    always: true
    request:
      path: { id: "{{userId}}" }
`;

export const scenarios: ScenarioView[] = [
  {
    id: "register-and-fetch-user",
    name: "Register a user and fetch it",
    file: "register-and-fetch-user.scenario.yaml",
    draft: false,
    approved: true,
    hash: "sha256:5f0c1a9b",
    yaml: registerYaml,
    scenario: {
      schema: "apiwitness.scenario/v1",
      id: "register-and-fetch-user",
      name: "Register a user and fetch it",
      purpose: "The id returned on creation can be used to read the user.",
      steps: [
        {
          id: "create-user",
          operation: create,
          condition: "success",
          request: {
            body: { name: "Example User", email: "{{$randomEmail}}", role: "MEMBER" },
          },
          extract: { userId: "body.id" },
          assert: [
            { status: 201, evidence: created },
            { body: "id", exists: true, evidence: `response_schema:${create}:success` },
          ],
        },
        {
          id: "fetch-user",
          operation: "GET /api/users/{id}",
          condition: "success",
          request: { path: { id: "{{userId}}" } },
          assert: [
            { status: 200, evidence: "outcome:GET /api/users/{id}:success:200" },
            { body: "name", equals: "Example User" },
            { max_ms: 500 },
          ],
        },
        {
          id: "delete-user",
          operation: remove,
          always: true,
          request: { path: { id: "{{userId}}" } },
          assert: [{ status: 204, evidence: `outcome:${remove}:success:204` }],
        },
      ],
    },
    report: {
      valid: true,
      issues: [
        {
          severity: "warning",
          code: "unproven_assertion",
          step_id: "fetch-user",
          line: 30,
          message: "Nothing proves that name equals this value.",
        },
      ],
      labels: [
        { step_id: "create-user", index: 0, label: "Declared", evidence: created },
        {
          step_id: "create-user",
          index: 1,
          label: "Declared",
          evidence: `response_schema:${create}:success`,
        },
        {
          step_id: "fetch-user",
          index: 0,
          label: "Framework rule",
          evidence: "outcome:GET /api/users/{id}:success:200",
        },
        { step_id: "fetch-user", index: 1, label: "Needs review" },
        { step_id: "fetch-user", index: 2, label: "User limit" },
        {
          step_id: "delete-user",
          index: 0,
          label: "Declared",
          evidence: `outcome:${remove}:success:204`,
        },
      ],
    },
  },
  {
    id: "reject-duplicate-email",
    name: "Reject a duplicate email",
    file: "drafts/reject-duplicate-email.scenario.yaml",
    created_by: "agent:claude-code",
    draft: true,
    approved: false,
    hash: "sha256:91d4e7c2",
    yaml: duplicateYaml,
    scenario: {
      schema: "apiwitness.scenario/v1",
      id: "reject-duplicate-email",
      name: "Reject a duplicate email",
      purpose: "Registering the same email twice is refused.",
      created_by: "agent:claude-code",
      vars: { email: "{{$randomEmail}}" },
      steps: [
        {
          id: "create-user",
          operation: create,
          condition: "success",
          request: { body: { name: "First User", email: "{{email}}", role: "MEMBER" } },
          extract: { userId: "body.id" },
          assert: [{ status: 201, evidence: created }],
        },
        {
          id: "register-again",
          operation: create,
          condition: "exception:DuplicateEmailException",
          request: { body: { name: "Second User", email: "{{email}}", role: "MEMBER" } },
          assert: [{ status: 409, evidence: duplicate }, { header: "Content-Type" }],
        },
        {
          id: "delete-user",
          operation: remove,
          always: true,
          request: { path: { id: "{{userId}}" } },
        },
      ],
    },
    report: {
      valid: true,
      issues: [
        {
          severity: "warning",
          code: "unproven_assertion",
          step_id: "register-again",
          line: 28,
          message: "Nothing proves that the header Content-Type is present.",
        },
      ],
      labels: [
        { step_id: "create-user", index: 0, label: "Declared", evidence: created },
        { step_id: "register-again", index: 0, label: "Derived", evidence: duplicate },
        { step_id: "register-again", index: 1, label: "Needs review" },
      ],
    },
  },
];
