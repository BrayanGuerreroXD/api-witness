import { describe, expect, it } from "vitest";
import type { FactView } from "../api/types";
import { describeFact } from "./describe";

describe("describeFact", () => {
  it("names a whole body and shows its schema", () => {
    const body = {
      id: "parameter:POST /api/users:body",
      kind: "parameter",
      subject: "body",
      value: { location: "body", required: true, schema: "Body_register" },
    } as FactView;
    expect(describeFact(body)).toEqual({
      name: "body",
      detail: "body · Body_register · required",
    });
  });
});
