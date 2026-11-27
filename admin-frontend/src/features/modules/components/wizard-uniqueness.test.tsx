// @vitest-environment jsdom

// Unicidad como SELECTOR múltiple de columnas de la tabla objetivo efectiva:
// agregar/quitar columnas (chips), columnas inválidas visibles que bloquean el
// guardado, selector deshabilitado sin tabla objetivo y Bug #2 (cambiar la
// plantilla de conexión NO debe vaciar `uniqueness.columns`).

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

// Dos plantillas para poder CAMBIAR de una a otra en el <select>.
vi.mock("@/features/connections/hooks", () => ({
  useConnectionTemplates: () => ({
    data: [
      { id: "tmpl-1", name: "Postgres local", kind: "postgres", fields: [] },
      { id: "tmpl-2", name: "Postgres super-app", kind: "postgres", fields: [] },
    ],
  }),
}));

import { ModuleWizard } from "@/features/modules/components/module-wizard";

afterEach(() => {
  cleanup();
  setPageTitle(null);
  vi.clearAllMocks();
});

const UNIQ_COLUMNS = ["padr_numero", "valor_lista", "valor_objeto"];

/**
 * Estado de edición multi-tabla con una acción create cuyo `uniqueness.columns`
 * ya trae las 3 columnas del caso real.
 */
function multiTableCreateState(): WizardState {
  return {
    ...emptyWizardState(),
    slug: "qa-medios-pago-x-comercio",
    name: "Medios de pago por comercio",
    connectionTemplateId: "tmpl-1",
    pgTable: "gt_valores",
    pgWhitelist: {
      gt_valores: ["valo_numero"],
      gt_valores_hijo: ["padr_numero", "valor_lista", "valor_objeto"],
    },
    foreignTables: ["gt_valores_hijo"],
    columns: [{ ...defaultColumn("valo_numero", 0, "gt_valores"), isPrimaryKey: true, editable: false }],
    actions: [
      {
        actionKey: "list",
        kind: "list",
        label: "Listar",
        placement: "header",
        destructive: false,
        permAction: "ver",
        isWrite: false,
        sqlOp: "SELECT",
        inputFields: [],
        uniqueness: emptyUniquenessFormState(),
      },
      {
        actionKey: "crear",
        kind: "create",
        label: "Crear",
        placement: "header",
        destructive: false,
        permAction: "crear",
        isWrite: true,
        sqlOp: "INSERT",
        inputFields: [],
        targetTable: "gt_valores_hijo",
        uniqueness: { columns: [...UNIQ_COLUMNS], message: "Ya existe este medio de pago para el comercio" },
      },
    ],
  };
}

function openActions() {
  const nav = screen.getByRole("navigation", { name: "Secciones del asistente" });
  fireEvent.click(within(nav).getByRole("button", { name: /Acciones/ }));
}

function save() {
  fireEvent.click(screen.getByRole("button", { name: "Guardar cambios" }));
}

function savedCreate() {
  const payload = updateMutate.mock.calls[0][0];
  return payload.actions.find((a: { kind: string }) => a.kind === "create");
}

function withUniqueness(columns: string[], patch: Partial<WizardState["actions"][number]> = {}) {
  const s = multiTableCreateState();
  const create = s.actions.find((a) => a.kind === "create");
  if (create) {
    create.uniqueness = { columns, message: "" };
    Object.assign(create, patch);
  }
  return s;
}

describe("Bug #2 — cambiar la plantilla no resetea uniqueness.columns", () => {
  it("conserva las columnas de unicidad (visibles + estado) tras cambiar la plantilla", () => {
    render(<ModuleWizard initial={multiTableCreateState()} editSlug="qa-medios-pago-x-comercio" />);
    const nav = screen.getByRole("navigation", { name: "Secciones del asistente" });
    openActions();
    const chips = () => within(screen.getByRole("list", { name: "Columnas de unicidad elegidas" }));
    for (const c of UNIQ_COLUMNS) {
      expect(chips().getByText(c)).toBeInTheDocument();
    }
    fireEvent.click(within(nav).getByRole("button", { name: /Origen y conexión/ }));
    const templateSelect = screen.getByLabelText("Plantilla de conexión") as HTMLSelectElement;
    fireEvent.change(templateSelect, { target: { value: "tmpl-2" } });
    expect(templateSelect.value).toBe("tmpl-2");
    fireEvent.click(within(nav).getByRole("button", { name: /Acciones/ }));
    for (const c of UNIQ_COLUMNS) {
      expect(chips().getByText(c)).toBeInTheDocument();
    }
    save();
    expect(updateMutate).toHaveBeenCalledTimes(1);
    const payload = updateMutate.mock.calls[0][0];
    expect(payload.dataSource.connectionTemplateId).toBe("tmpl-2");
    expect(savedCreate().uniqueness.columns).toEqual(UNIQ_COLUMNS);
  });
});

describe("Selector de columnas de unicidad", () => {
  it("agrega columnas desde la lista en orden y las quita con el chip", () => {
    render(<ModuleWizard initial={withUniqueness([])} editSlug="qa-medios-pago-x-comercio" />);
    openActions();
    const trigger = screen.getByLabelText("Unicidad: columnas (opcional)");
    for (const c of ["valor_objeto", "padr_numero"]) {
      fireEvent.click(trigger);
      fireEvent.click(screen.getByRole("option", { name: c }));
    }
    // Una columna ya elegida no vuelve a ofrecerse.
    fireEvent.click(trigger);
    expect(screen.queryByRole("option", { name: "padr_numero" })).not.toBeInTheDocument();
    expect(screen.getByRole("option", { name: "valor_lista" })).toBeInTheDocument();
    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("button", { name: "Quitar columna valor_objeto" }));
    save();
    expect(savedCreate().uniqueness.columns).toEqual(["padr_numero"]);
  });

  it("sin columnas no emite uniqueness (omitempty)", () => {
    render(<ModuleWizard initial={withUniqueness(["padr_numero"])} editSlug="qa-medios-pago-x-comercio" />);
    openActions();
    fireEvent.click(screen.getByRole("button", { name: "Quitar columna padr_numero" }));
    save();
    expect(savedCreate().uniqueness).toBeUndefined();
  });

  it("columna ajena a la tabla objetivo: se ve inválida, no se borra y bloquea el guardado", () => {
    render(<ModuleWizard initial={withUniqueness(["padr_numero", "fantasma"])} editSlug="qa-medios-pago-x-comercio" />);
    openActions();
    expect(screen.getByText("fantasma")).toBeInTheDocument();
    expect(screen.getByText(/no existe en gt_valores_hijo/)).toBeInTheDocument();
    save();
    expect(updateMutate).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Quitar columna fantasma" }));
    save();
    expect(updateMutate).toHaveBeenCalledTimes(1);
    expect(savedCreate().uniqueness.columns).toEqual(["padr_numero"]);
  });

  it("al cambiar la tabla objetivo, las columnas que no existen en la nueva quedan inválidas", () => {
    render(<ModuleWizard initial={withUniqueness(["padr_numero"])} editSlug="qa-medios-pago-x-comercio" />);
    openActions();
    expect(screen.queryByText(/no existe en/)).not.toBeInTheDocument();
    fireEvent.change(screen.getByDisplayValue("gt_valores_hijo"), { target: { value: "gt_valores" } });
    expect(screen.getByText("padr_numero")).toBeInTheDocument();
    expect(screen.getByText(/no existe en gt_valores/)).toBeInTheDocument();
  });

  it("sin tabla objetivo resuelta el selector está deshabilitado con ayuda", () => {
    const s = withUniqueness([]);
    s.pgTable = "";
    s.foreignTables = ["gt_valores_hijo"];
    const create = s.actions.find((a) => a.kind === "create");
    if (create) {
      create.targetTable = "";
    }
    render(<ModuleWizard initial={s} editSlug="qa-medios-pago-x-comercio" />);
    openActions();
    expect(screen.getByLabelText("Unicidad: columnas (opcional)")).toBeDisabled();
    expect(screen.getByText("Elige primero la tabla objetivo.")).toBeInTheDocument();
  });
});
