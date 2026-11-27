// @vitest-environment jsdom

// Módulo de UNA tabla: la tabla objetivo de "crear" es implícitamente la
// principal. El asistente la muestra en solo lectura (sin selector) y NO emite
// `targetTable` en el payload; el backend la resuelve. En multi-tabla se conserva
// el selector "Tabla objetivo del INSERT".

import "@testing-library/jest-dom/vitest";
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";

import {
  defaultColumn,
  emptyUniquenessFormState,
  emptyWizardState,
  type WizardState,
} from "@/features/modules/schema";
import { setPageTitle } from "@/lib/page-chrome";

const updateMutate = vi.fn();

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn() }),
}));

vi.mock("@/features/modules/hooks", () => ({
  useCreateModuleDef: () => ({ mutate: vi.fn(), isPending: false, isError: false }),
  useUpdateModuleDef: () => ({ mutate: updateMutate, isPending: false, isError: false }),
  useModuleDef: () => ({ data: undefined, isFetching: false, isError: false, error: null }),
  useVisibleModules: () => ({ data: [] }),
}));

vi.mock("@/features/connections/hooks", () => ({
  useConnectionTemplates: () => ({
    data: [{ id: "tmpl-1", name: "Postgres local", kind: "postgres", fields: [] }],
  }),
}));

import { ModuleWizard } from "@/features/modules/components/module-wizard";

afterEach(() => {
  cleanup();
  setPageTitle(null);
  vi.clearAllMocks();
});

function createAction(): WizardState["actions"][number] {
  return {
    actionKey: "crear",
    kind: "create",
    label: "Crear",
    placement: "header",
    destructive: false,
    permAction: "crear",
    isWrite: true,
    sqlOp: "INSERT",
    inputFields: [],
    uniqueness: { columns: ["merchant_name"], message: "" },
  };
}

function singleTableState(): WizardState {
  return {
    ...emptyWizardState(),
    slug: "merchant-gp",
    name: "Merchant",
    connectionTemplateId: "tmpl-1",
    pgTable: "merchant",
    pgWhitelist: { merchant: ["id", "merchant_name"] },
    columns: [{ ...defaultColumn("id", 0, "merchant"), isPrimaryKey: true, editable: false }],
    actions: [createAction()],
  };
}

function openActions() {
  const nav = screen.getByRole("navigation", { name: "Secciones del asistente" });
  fireEvent.click(within(nav).getByRole("button", { name: /Acciones/ }));
}

describe("Módulo de una tabla: tabla objetivo implícita", () => {
  it("muestra la principal en solo lectura, sin selector, y no emite targetTable", () => {
    render(<ModuleWizard initial={singleTableState()} editSlug="merchant-gp" />);
    openActions();

    expect(screen.queryByText("Tabla objetivo del INSERT")).not.toBeInTheDocument();
    expect(screen.getByText(/Tabla objetivo:/)).toHaveTextContent("Tabla objetivo: merchant");

    fireEvent.click(screen.getByRole("button", { name: "Guardar cambios" }));
    expect(updateMutate).toHaveBeenCalledTimes(1);
    const payload = updateMutate.mock.calls[0][0];
    const create = payload.actions.find((a: { kind: string }) => a.kind === "create");
    expect(create.targetTable).toBeUndefined();
    expect(create.uniqueness.columns).toEqual(["merchant_name"]);
  });

  it("en multi-tabla conserva el selector y no muestra el texto de solo lectura", () => {
    const state: WizardState = {
      ...singleTableState(),
      foreignTables: ["merchant_hijo"],
      pgWhitelist: { merchant: ["id"], merchant_hijo: ["merchant_name"] },
      actions: [{ ...createAction(), targetTable: "merchant_hijo", uniqueness: emptyUniquenessFormState() }],
    };
    render(<ModuleWizard initial={state} editSlug="merchant-gp" />);
    openActions();

    expect(screen.getByText("Tabla objetivo del INSERT")).toBeInTheDocument();
    expect(screen.queryByText(/Tabla objetivo:/)).not.toBeInTheDocument();
  });
});
