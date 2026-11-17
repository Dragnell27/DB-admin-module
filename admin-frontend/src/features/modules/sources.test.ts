import { describe, expect, it } from "vitest";

import { ENABLED_SOURCES, SOURCE_OPTIONS, toSourceType } from "@/features/modules/sources";

describe("toSourceType", () => {
  it("conserva los orígenes conocidos", () => {
    expect(toSourceType("postgres")).toBe("postgres");
    expect(toSourceType("dynamodb")).toBe("dynamodb");
  });

  it("cualquier valor desconocido o ausente es postgres", () => {
    for (const raw of ["api", "", "POSTGRES", undefined, null, 42, {}]) {
      expect(toSourceType(raw)).toBe("postgres");
    }
  });
});

describe("orígenes habilitados", () => {
  it("solo PostgreSQL está habilitado en F0", () => {
    expect(ENABLED_SOURCES).toEqual(["postgres"]);
  });

  it("todo origen habilitado figura en el catálogo", () => {
    const values = SOURCE_OPTIONS.map((o) => o.value);
    for (const s of ENABLED_SOURCES) expect(values).toContain(s);
  });
});
