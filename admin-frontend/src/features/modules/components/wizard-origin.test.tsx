// @vitest-environment jsdom

// Selector de origen de la sección «Origen y conexión» (AC-F0-8): solo PostgreSQL
// activo, deshabilitado al editar, y plantillas filtradas por kind.

import "@testing-library/jest-dom/vitest";
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, within } from "@testing-library/react";

vi.mock("@/features/modules/hooks", () => ({
  useModuleDef: () => ({ data: undefined, isFetching: false, isError: false, error: null }),
  useVisibleModules: () => ({ data: [] }),
}));

import { OriginSection } from "@/features/modules/components/wizard-sections";
import { emptyWizardState } from "@/features/modules/schema";
import type { ConnectionTemplate } from "@/features/connections/types";

afterEach(() => cleanup());

const templates: ConnectionTemplate[] = [
  { id: "t-pg", name: "Postgres local", kind: "postgres", fields: [], hasFixedValues: true, usedByModules: 0 },
  { id: "t-dy", name: "Dynamo prod", kind: "dynamodb", fields: [], hasFixedValues: true, usedByModules: 0 },
];

function renderOrigin(isEdit: boolean) {
  render(
    <OriginSection
      state={{ ...emptyWizardState(), sourceType: "postgres" }}
      patch={vi.fn()}
      isEdit={isEdit}
      templates={templates}
    />,
  );
}

describe("OriginSection — selector de origen", () => {
  it("ofrece solo PostgreSQL y muestra solo plantillas de ese kind", () => {
    renderOrigin(false);

    const source = screen.getByLabelText("Tipo de origen");
    const sourceOptions = within(source as HTMLElement)
      .getAllByRole("option")
      .map((o) => (o as HTMLOptionElement).textContent);
    expect(sourceOptions).toEqual(["PostgreSQL"]);
    expect(source).toBeEnabled();

    const template = screen.getByLabelText("Plantilla de conexión");
    const templateOptions = within(template as HTMLElement)
      .getAllByRole("option")
      .map((o) => (o as HTMLOptionElement).textContent);
    expect(templateOptions).toEqual(["Selecciona una plantilla…", "Postgres local"]);
  });

  it("queda deshabilitado al editar", () => {
    renderOrigin(true);
    expect(screen.getByLabelText("Tipo de origen")).toBeDisabled();
  });
});
