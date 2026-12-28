/*
 * The five operations of testdata/spring/users-mvc. The reader finds no gaps in
 * that project: the gap, the agent trace, the hypothesis, the conflict, the
 * stale mark and the observations are illustrative, so every state has a screen.
 */
import type { FactView, GapView, OperationView } from "../api/types";
import {
  at,
  controller,
  declared,
  derived,
  fact,
  handler,
  repository,
  responseDto,
  role,
  rule,
  type Support,
  service,
  traced,
  unsupported,
} from "./build";
import {
  createConstraints,
  createFields,
  pageFields,
  updateConstraints,
  updateFields,
  userFields,
} from "./schemas";

const list = "GET /api/users";
const create = "POST /api/users";
const get = "GET /api/users/{id}";
const update = "PUT /api/users/{id}";
const remove = "DELETE /api/users/{id}";

function declaration(operation: string, line: number): FactView {
  const [method, path] = operation.split(" ");
  const value = { method, path };
  return fact(`operation:${operation}`, "operation", value, declared(at(controller, line)), {
    operation,
  });
}

function param(
  operation: string,
  location: string,
  name: string,
  type: string,
  line: number,
): FactView {
  const id = `parameter:${operation}:${location === "body" ? "body" : `${location}.${name}`}`;
  const value = { location, name, type, required: location !== "query" };
  return fact(id, "parameter", value, declared(at(controller, line)), { operation });
}

function outcome(
  operation: string,
  condition: string,
  status: number,
  support: Support,
  extra: Partial<FactView> = {},
): FactView {
  const id = `outcome:${operation}:${condition}:${status}`;
  return fact(id, "outcome", { condition, status }, support, { operation, ...extra });
}

function response(operation: string, schema: string, line: number): FactView {
  const id = `response_schema:${operation}:success`;
  const value = { condition: "success", schema };
  return fact(id, "response_schema", value, declared(at(controller, line)), { operation });
}

function call(operation: string, from: string, to: string, line: number, target: number): FactView {
  const file = from.startsWith("UserService") ? service : controller;
  const targetFile = to.startsWith("UserService") ? service : repository;
  const support = derived(at(file, line), at(targetFile, target));
  return fact(`call:${from}:${to}`, "call", { from, to }, support, { operation });
}

const seen = { run_id: "run-0142", environment: "local", at: "2026-12-27T14:03:11Z" };

const orderGap: GapView = {
  id: "gap:list-order",
  reason: "unsupported_syntax",
  operation: list,
  symbol: "UserController.list",
  message: "The stream that builds the page is not followed, so the order of items is unknown.",
  source: at(controller, 40, 44),
  blocks: ["assertions on the order of items"],
  trace_ids: ["trace-7"],
};

function operation(id: string, handlerName: string, view: Partial<OperationView>): OperationView {
  const [method = "", path = ""] = id.split(" ");
  const groups = [
    view.declaration,
    view.parameters,
    view.schema_fields,
    view.constraints,
    view.outcomes,
    view.response_schemas,
    view.calls,
  ];
  const facts = groups.flatMap((group) => group ?? []);
  return {
    id,
    method,
    path,
    handler: handlerName,
    facts: facts.length,
    gaps: view.gap_details?.length ?? 0,
    gap_details: [],
    stale_facts: facts.filter((f) => f.stale).length,
    ...view,
  };
}

export const operations: OperationView[] = [
  operation(list, "UserController.list", {
    declaration: [declaration(list, 35)],
    parameters: [
      param(list, "query", "page", "integer", 37),
      param(list, "query", "size", "integer", 38),
    ],
    outcomes: [outcome(list, "success", 200, rule("spring.mapping.200", at(controller, 35)))],
    response_schemas: [response(list, "PageResponse<UserResponse>", 36)],
    schema_fields: [...pageFields, ...userFields],
    constraints: [
      fact(
        "constraint:PageResponse<UserResponse>.items:order_id",
        "constraint",
        { rule: "ordered_by", args: { field: "id" } },
        traced(
          "trace-7",
          [at(repository, 15), at(repository, 18, 20)],
          ["The stream in the controller keeps the order of the repository."],
        ),
        {
          subject: "PageResponse<UserResponse>.items",
          proposed_by: "agent:claude-code",
          conflicts: ["constraint:PageResponse<UserResponse>.items:order_name"],
        },
      ),
      fact(
        "constraint:PageResponse<UserResponse>.items:order_name",
        "constraint",
        { rule: "ordered_by", args: { field: "name" } },
        unsupported,
        {
          subject: "PageResponse<UserResponse>.items",
          conflicts: ["constraint:PageResponse<UserResponse>.items:order_id"],
        },
      ),
    ],
    calls: [
      call(list, "UserController.list", "UserService.list", 39, 22),
      call(list, "UserService.list", "UserRepository.findAll", 23, 18),
    ],
    gap_details: [orderGap],
  }),
  operation(create, "UserController.create", {
    declaration: [declaration(create, 48)],
    parameters: [param(create, "body", "request", "ref:CreateUserRequest", 51)],
    schema_fields: [...createFields, ...userFields],
    constraints: createConstraints,
    outcomes: [
      outcome(create, "success", 201, declared(at(controller, 49)), {
        observation: { ...seen, result: "confirmed", step_id: "create-user", observed_status: 201 },
      }),
      outcome(create, "invalid_input", 400, rule("spring.valid-body.400", at(controller, 51))),
      outcome(
        create,
        "exception:DuplicateEmailException",
        409,
        derived(at(service, 31, 33), at(handler, 12, 13)),
        {
          observation: {
            ...seen,
            result: "contradicted",
            step_id: "register-again",
            observed_status: 500,
          },
        },
      ),
    ],
    response_schemas: [response(create, "UserResponse", 50)],
    calls: [
      call(create, "UserController.create", "UserService.register", 52, 30),
      call(create, "UserService.register", "UserRepository.existsByEmail", 31, 32),
      call(create, "UserService.register", "UserRepository.save", 34, 36),
    ],
  }),
  operation(get, "UserController.get", {
    declaration: [declaration(get, 56)],
    parameters: [param(get, "path", "id", "integer", 58)],
    schema_fields: userFields,
    constraints: [
      fact(
        "constraint:UserResponse.role:enum",
        "constraint",
        { rule: "enum", enum: ["ADMIN", "MEMBER"] },
        derived(at(responseDto, 9), at(role, 3, 6)),
        { subject: "UserResponse.role" },
      ),
    ],
    outcomes: [
      outcome(get, "success", 200, rule("spring.mapping.200", at(controller, 56))),
      outcome(get, "not_found", 404, declared(at(controller, 60))),
    ],
    response_schemas: [response(get, "UserResponse", 57)],
    calls: [
      call(get, "UserController.get", "UserService.find", 59, 26),
      call(get, "UserService.find", "UserRepository.findById", 27, 22),
    ],
  }),
  operation(update, "UserController.update", {
    declaration: [declaration(update, 64)],
    parameters: [
      param(update, "path", "id", "integer", 66),
      param(update, "body", "request", "ref:UpdateUserRequest", 67),
    ],
    schema_fields: [...updateFields, ...userFields],
    constraints: updateConstraints,
    outcomes: [
      outcome(update, "success", 200, rule("spring.mapping.200", at(controller, 64))),
      outcome(update, "invalid_input", 400, rule("spring.valid-body.400", at(controller, 67))),
      outcome(update, "not_found", 404, declared(at(controller, 69))),
      outcome(
        update,
        "exception:DuplicateEmailException",
        409,
        derived(at(service, 39, 41), at(handler, 12, 13)),
      ),
    ],
    response_schemas: [response(update, "UserResponse", 65)],
    calls: [
      call(update, "UserController.update", "UserService.find", 68, 26),
      call(update, "UserController.update", "UserService.update", 70, 37),
      call(update, "UserService.update", "UserRepository.findByEmail", 38, 26),
      call(update, "UserService.update", "UserRepository.save", 42, 36),
    ],
  }),
  operation(remove, "UserController.delete", {
    declaration: [declaration(remove, 74)],
    parameters: [param(remove, "path", "id", "integer", 77)],
    outcomes: [
      outcome(remove, "success", 204, declared(at(controller, 75))),
      outcome(remove, "not_found", 404, declared(at(controller, 79))),
    ],
    calls: [
      call(remove, "UserController.delete", "UserService.find", 78, 26),
      call(remove, "UserController.delete", "UserService.delete", 80, 46),
      call(remove, "UserService.delete", "UserRepository.delete", 47, 43),
    ],
  }),
];
