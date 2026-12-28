/* Run history and one pending approval over the fixture scenarios. */
import type { Evidence } from "../api/types";
import type { ApprovalView, Run } from "../api/types-scenarios";
import { at, handler, service } from "./build";

const baseUrl = "http://127.0.0.1:8080";
const json = { "Content-Type": ["application/json"] };

const source = (ref: ReturnType<typeof at>): Evidence => ({ type: "source", source: ref });
const duplicateEvidence = [source(at(service, 31, 33)), source(at(handler, 12, 13))];
const createdEvidence = [source(at("web/UserController.java", 49))];

const user = (name: string) =>
  `{\n  "name": "${name}",\n  "email": "u-8f3a21@example.test",\n  "role": "MEMBER"\n}`;

const createStep: NonNullable<Run["steps"]>[number] = {
  step_id: "create-user",
  operation: "POST /api/users",
  condition: "success",
  state: "passed",
  started_at: "2026-12-27T14:03:10Z",
  duration_ms: 182,
  request: { method: "POST", url: `${baseUrl}/api/users`, headers: json, body: user("First User") },
  response: {
    status: 201,
    headers: json,
    body: '{\n  "id": 41,\n  "name": "First User",\n  "email": "u-8f3a21@example.test",\n  "role": "MEMBER"\n}',
  },
  assertions: [
    {
      assertion: { status: 201 },
      passed: true,
      expected: "201",
      received: "201",
      label: "Declared",
      evidence: createdEvidence,
    },
  ],
  extracted: { userId: 41 },
};

export const runs: Run[] = [
  {
    id: "run-0142",
    scenario_id: "reject-duplicate-email",
    scenario_hash: "sha256:91d4e7c2",
    environment: "local",
    base_url: baseUrl,
    state: "failed",
    started_at: "2026-12-27T14:03:10Z",
    finished_at: "2026-12-27T14:03:11Z",
    steps: [
      createStep,
      {
        step_id: "register-again",
        operation: "POST /api/users",
        condition: "exception:DuplicateEmailException",
        state: "assertion_failed",
        message:
          "status: expected 409, received 500. [Derived] The API does not do what was derived from its code. Evidence: src/main/java/com/example/users/service/UserService.java:31-33; src/main/java/com/example/users/web/ApiExceptionHandler.java:12-13.",
        started_at: "2026-12-27T14:03:10Z",
        duration_ms: 64,
        request: {
          method: "POST",
          url: `${baseUrl}/api/users`,
          headers: json,
          body: user("Second User"),
        },
        response: {
          status: 500,
          headers: json,
          body: '{\n  "status": 500,\n  "error": "Internal Server Error",\n  "message": "<script>alert(1)</script>"\n}',
        },
        assertions: [
          {
            assertion: { status: 409 },
            passed: false,
            expected: "409",
            received: "500",
            label: "Derived",
            evidence: duplicateEvidence,
          },
          {
            assertion: { header: "Content-Type" },
            passed: true,
            expected: "present",
            received: "application/json",
            label: "Needs review",
          },
        ],
      },
      {
        step_id: "delete-user",
        operation: "DELETE /api/users/{id}",
        always: true,
        state: "passed",
        started_at: "2026-12-27T14:03:11Z",
        duration_ms: 21,
        request: { method: "DELETE", url: `${baseUrl}/api/users/41` },
        response: { status: 204 },
      },
    ],
  },
  {
    id: "run-0141",
    scenario_id: "register-and-fetch-user",
    scenario_hash: "sha256:5f0c1a9b",
    environment: "local",
    base_url: baseUrl,
    state: "passed",
    started_at: "2026-12-27T11:47:02Z",
    finished_at: "2026-12-27T11:47:03Z",
    steps: [createStep],
  },
  {
    id: "run-0140",
    scenario_id: "register-and-fetch-user",
    scenario_hash: "sha256:5f0c1a9b",
    environment: "local",
    base_url: baseUrl,
    state: "cancelled",
    started_at: "2026-12-26T18:20:44Z",
    finished_at: "2026-12-26T18:20:45Z",
    steps: [
      { step_id: "create-user", operation: "POST /api/users", state: "cancelled" },
      { step_id: "fetch-user", operation: "GET /api/users/{id}", state: "skipped" },
    ],
  },
];

export const approvals: ApprovalView[] = [
  {
    id: "apr-19",
    state: "pending",
    code: "K7Q2",
    requested_by: "agent:claude-code",
    created_at: "2026-12-27T14:10:00Z",
    expires_at: "2026-12-27T14:20:00Z",
    plan: {
      scenario_id: "reject-duplicate-email",
      scenario_name: "Reject a duplicate email",
      scenario_hash: "sha256:91d4e7c2",
      environment: "local",
      base_url: baseUrl,
      allow_unattended: false,
      requests: [
        { method: "POST", url: `${baseUrl}/api/users` },
        { method: "POST", url: `${baseUrl}/api/users` },
        { method: "DELETE", url: `${baseUrl}/api/users/{{userId}}` },
      ],
      unproven: [{ step_id: "register-again", index: 1, label: "Needs review" }],
    },
  },
];
