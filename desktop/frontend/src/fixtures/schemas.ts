/* Schema fields and constraints of the fixture types, at their real lines. */
import type { FactView } from "../api/types";
import {
  addressDto,
  at,
  createDto,
  declared,
  derived,
  fact,
  pageDto,
  responseDto,
  role,
  type Support,
  updateDto,
} from "./build";

function field(subject: string, type: string, support: Support, required?: boolean): FactView {
  const name = subject.slice(subject.lastIndexOf(".") + 1);
  const value = { name, type, required };
  return fact(`schema_field:${subject}`, "schema_field", value, support, { subject });
}

function constraint(
  subject: string,
  rule: string,
  support: Support,
  args?: Record<string, string>,
): FactView {
  const value = { rule, args, enum: rule === "enum" ? ["ADMIN", "MEMBER"] : undefined };
  return fact(`constraint:${subject}:${rule}`, "constraint", value, support, { subject });
}

const roleEnum = at(role, 3, 6);

export const createFields = [
  field("CreateUserRequest.name", "string", declared(at(createDto, 13)), true),
  field("CreateUserRequest.email", "string", declared(at(createDto, 16)), true),
  field("CreateUserRequest.role", "ref:Role", declared(at(createDto, 18)), true),
  field("CreateUserRequest.address", "ref:AddressRequest", declared(at(createDto, 19, 20))),
  field("AddressRequest.street", "string", declared(at(addressDto, 8)), true),
  field("AddressRequest.city", "string", declared(at(addressDto, 11)), true),
];

export const createConstraints = [
  constraint("CreateUserRequest.name", "not_blank", declared(at(createDto, 11))),
  constraint("CreateUserRequest.name", "size", declared(at(createDto, 12)), {
    min: "2",
    max: "100",
  }),
  constraint("CreateUserRequest.email", "not_blank", declared(at(createDto, 14))),
  constraint("CreateUserRequest.email", "email", declared(at(createDto, 15))),
  constraint("CreateUserRequest.role", "not_null", declared(at(createDto, 17))),
  constraint("CreateUserRequest.role", "enum", derived(at(createDto, 18), roleEnum)),
  constraint("AddressRequest.street", "not_blank", declared(at(addressDto, 7))),
  constraint("AddressRequest.city", "not_blank", declared(at(addressDto, 9))),
  constraint("AddressRequest.city", "size", declared(at(addressDto, 10)), { max: "60" }),
];

export const updateFields = [
  field("UpdateUserRequest.name", "string", declared(at(updateDto, 13)), true),
  field("UpdateUserRequest.email", "string", declared(at(updateDto, 17)), true),
  field("UpdateUserRequest.role", "ref:Role", declared(at(updateDto, 20)), true),
];

export const updateConstraints = [
  constraint("UpdateUserRequest.name", "not_blank", declared(at(updateDto, 11))),
  {
    ...constraint("UpdateUserRequest.name", "size", declared(at(updateDto, 12)), {
      min: "2",
      max: "100",
    }),
    stale: true,
  },
  constraint("UpdateUserRequest.email", "not_blank", declared(at(updateDto, 15))),
  constraint("UpdateUserRequest.email", "email", declared(at(updateDto, 16))),
  constraint("UpdateUserRequest.role", "not_null", declared(at(updateDto, 19))),
  constraint("UpdateUserRequest.role", "enum", derived(at(updateDto, 20), roleEnum)),
];

export const userFields = [
  field("UserResponse.id", "integer", declared(at(responseDto, 6))),
  field("UserResponse.name", "string", declared(at(responseDto, 7))),
  field("UserResponse.email", "string", declared(at(responseDto, 8))),
  field("UserResponse.role", "ref:Role", declared(at(responseDto, 9))),
];

export const pageFields = [
  field("PageResponse<UserResponse>.items", "array<ref:UserResponse>", declared(at(pageDto, 6))),
  field("PageResponse<UserResponse>.page", "integer", declared(at(pageDto, 7))),
  field("PageResponse<UserResponse>.total", "integer", declared(at(pageDto, 8))),
];
