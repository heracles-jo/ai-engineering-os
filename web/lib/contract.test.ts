import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

import { usedFields, usedOperations } from "./api";
import { envelopeFields } from "./events";
import { m } from "./messages";

// The console's types are written by hand. This holds them against the
// contract: a field or an operation the console uses that the contract
// does not have fails here, before a browser finds out.
const contract = JSON.parse(readFileSync(fileURLToPath(new URL("../../api/openapi/openapi.yaml", import.meta.url)), "utf8"));
const eventSchema = JSON.parse(readFileSync(fileURLToPath(new URL("../../api/events/event.schema.json", import.meta.url)), "utf8"));

describe("the console and the contract", () => {
  it("uses only fields the contract has", () => {
    for (const [schema, fields] of Object.entries(usedFields)) {
      const properties = contract.components.schemas[schema]?.properties;
      expect(properties, `schema ${schema}`).toBeTypeOf("object");
      for (const field of fields) expect(Object.keys(properties), `${schema}.${field}`).toContain(field);
    }
  });

  it("reads only fields of an event that the contract has", () => {
    for (const field of envelopeFields) expect(Object.keys(eventSchema.properties), field).toContain(field);
  });

  it("calls only operations the contract has", () => {
    const operations = new Set<string>();
    for (const path of Object.values<Record<string, { operationId?: string }>>(contract.paths)) {
      for (const operation of Object.values(path)) if (operation?.operationId) operations.add(operation.operationId);
    }
    for (const id of usedOperations) expect([...operations], id).toContain(id);
  });

  it("names only event types the contract has, and every one the server sends in this phase", () => {
    const types: string[] = eventSchema.properties.type.enum;
    for (const type of Object.keys(m.events)) expect(types, type).toContain(type);
    for (const type of types.filter((t) => t.startsWith("worker.") || t.startsWith("config."))) {
      expect(Object.keys(m.events), type).toContain(type);
    }
  });
});
