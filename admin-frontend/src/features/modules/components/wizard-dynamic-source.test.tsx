// @vitest-environment jsdom

// Fuente dinámica de un campo: Tabla, Columna ID, Columna etiqueta, Orden y la
// columna de cada filtro son SELECTORES limitados a las tablas definidas en el
// módulo (principal, foráneas, auxiliares). Valores guardados fuera de la lista
// se conservan y se marcan inválidos.

import "@testing-library/jest-dom/vitest";
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";

import {
  emptyStrategyFormState,
  emptyUniquenessFormState,
  emptyWizardState,
  moduleTableColumns,
  type FieldFormState,
  type WizardState,
} from "@/features/modules/schema";
import { setPageTitle } from "@/lib/page-chrome";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn() }),
}));

vi.mock("@/features/modules/hooks", () => ({
  useCreateModuleDef: () => ({ mutate: vi.fn(), isPending: false, isError: false }),
  useUpdateModuleDef: () => ({ mutate: vi.fn(), isPending: false, isError: false }),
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

function dynamicField(table: string, idColumn: string, labelColumn: string): FieldFormState {
  return {
    name: "",
    type: "string",
    required: false,
    source: "dynamic",
    rowField: "",
    constValue: "",
    options: [],
    defaultValue: "",
    dynamicSource: { table, idColumn, labelColumn, order: { column: "", direction: "asc" } },
    dynamicFilters: [{ field: "", valuesText: "" }],
    hidden: false,
    label: "",
    captureOnly: false,
    strategy: emptyStrategyFormState(),
    uid: "f-test",
  };
}

function stateWith(base: Partial<WizardState>, field: FieldFormState): WizardState {
  return {
    ...emptyWizardState(),
    slug: "mod",
    name: "Mod",
    connectionTemplateId: "tmpl-1",
    actions: [
      {
        actionKey: "crear",
        kind: "create",
        label: "Crear",
        placement: "header",
        destructive: false,
        permAction: "crear",
        isWrite: true,
        sqlOp: "INSERT",
        inputFields: [field],
        uniqueness: emptyUniquenessFormState(),
      },
    ],
    ...base,
  };
}

const WITH_TABLES: Partial<WizardState> = {
  pgTable: "gt_valores",
  foreignTables: ["gt_hijo"],
  auxTables: [{ table: "planes", columns: ["id", "nombre"] }],
  pgWhitelist: {
    gt_valores: ["valo_numero"],
    gt_hijo: ["padr_numero", "valor_lista"],
    planes: ["id", "nombre"],
  },
};

function openActions() {
  const nav = screen.getByRole("navigation", { name: "Secciones del asistente" });
  fireEvent.click(within(nav).getByRole("button", { name: /Acciones/ }));
}

function optionTexts(select: HTMLElement): string[] {
  return within(select).getAllByRole("option").map((o) => o.textContent ?? "");
}

describe("moduleTableColumns", () => {
  it("une principal, foráneas y auxiliares sin vacías ni repetidas", () => {
    const s = { ...emptyWizardState(), ...WITH_TABLES, foreignTables: ["gt_hijo", "", "planes"] };
    expect(Object.keys(moduleTableColumns(s))).toEqual(["gt_valores", "gt_hijo", "planes"]);
    expect(moduleTableColumns(s).planes).toEqual(["id", "nombre"]);
  });
});

function captureField(table: string, storeColumn: string): FieldFormState {
  return {
    ...dynamicField(table, "id", "nombre"),
    source: "fillStrategy",
    strategy: {
      ...emptyStrategyFormState(),
      kind: "capture-from-catalog",
      catalog: { table, idColumn: "id", labelColumn: "nombre", order: { column: "", direction: "asc" } },
      storeColumn,
    },
  };
}

describe("Columna a guardar (capture-from-catalog)", () => {
  it("ofrece la opción por defecto y las columnas de la tabla del catálogo", () => {
    render(
      <ModuleWizard initial={stateWith(WITH_TABLES, captureField("planes", ""))} editSlug="mod" />,
    );
    openActions();
    const select = screen.getByLabelText("Columna a guardar") as HTMLSelectElement;
    expect(optionTexts(select)).toEqual(["por defecto: columna ID", "id", "nombre"]);
    expect(select).not.toBeDisabled();
    fireEvent.change(select, { target: { value: "nombre" } });
    expect((screen.getByLabelText("Columna a guardar") as HTMLSelectElement).value).toBe("nombre");
  });

  it("al cambiar la tabla del catálogo conserva la columna y la marca inválida", () => {
    render(
      <ModuleWizard initial={stateWith(WITH_TABLES, captureField("planes", "nombre"))} editSlug="mod" />,
    );
    openActions();
    fireEvent.change(screen.getByLabelText("Tabla de la fuente dinámica"), {
      target: { value: "gt_hijo" },
    });
    const select = screen.getByLabelText("Columna a guardar") as HTMLSelectElement;
    expect(select.value).toBe("nombre");
    expect(select).toHaveAttribute("aria-invalid", "true");
  });

  it("sin tabla elegida queda deshabilitado con aviso", () => {
    render(
      <ModuleWizard initial={stateWith(WITH_TABLES, captureField("", ""))} editSlug="mod" />,
    );
    openActions();
    expect(screen.getByLabelText("Columna a guardar")).toBeDisabled();
    expect(screen.getByText(/Elige primero la tabla del catálogo/)).toBeInTheDocument();
  });
});

describe("Fuente dinámica como selectores", () => {
  it("la tabla ofrece solo las tablas del módulo y las columnas salen de la elegida", () => {
    render(
      <ModuleWizard
        initial={stateWith(WITH_TABLES, dynamicField("planes", "", ""))}
        editSlug="mod"
      />,
    );
    openActions();
    expect(optionTexts(screen.getByLabelText("Tabla de la fuente dinámica"))).toEqual([
      "— Selecciona tabla —",
      "gt_valores",
      "gt_hijo",
      "planes",
    ]);
    expect(optionTexts(screen.getByLabelText("Columna ID"))).toEqual([
      "— Selecciona columna —",
      "id",
      "nombre",
    ]);
    expect(optionTexts(screen.getByLabelText("Columna de orden"))).toEqual([
      "— Sin orden —",
      "id",
      "nombre",
    ]);
    // La columna del filtro también es un selector de la tabla elegida.
    expect(optionTexts(screen.getByLabelText("Columna del filtro"))).toEqual([
      "— Selecciona columna —",
      "id",
      "nombre",
    ]);
  });

  it("al cambiar de tabla, las columnas previas se conservan y se marcan inválidas", () => {
    render(
      <ModuleWizard
        initial={stateWith(WITH_TABLES, dynamicField("planes", "id", "nombre"))}
        editSlug="mod"
      />,
    );
    openActions();
    fireEvent.change(screen.getByLabelText("Tabla de la fuente dinámica"), {
      target: { value: "gt_hijo" },
    });
    const id = screen.getByLabelText("Columna ID") as HTMLSelectElement;
    expect(id.value).toBe("id");
    expect(id).toHaveAttribute("aria-invalid", "true");
    expect(screen.getAllByText(/no existe en gt_hijo/).length).toBeGreaterThan(0);
  });

  it("conserva y marca inválida una tabla guardada que no es del módulo", () => {
    render(
      <ModuleWizard
        initial={stateWith(WITH_TABLES, dynamicField("catalogo_externo", "id", "nombre"))}
        editSlug="mod"
      />,
    );
    openActions();
    const table = screen.getByLabelText("Tabla de la fuente dinámica") as HTMLSelectElement;
    expect(table.value).toBe("catalogo_externo");
    expect(table).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByText(/no está definida en el módulo/)).toBeInTheDocument();
  });

  it("sin tablas definidas muestra el aviso y deshabilita los selectores", () => {
    render(<ModuleWizard initial={stateWith({}, dynamicField("", "", ""))} editSlug="mod" />);
    openActions();
    expect(screen.getByText(/Define primero la tabla principal/)).toBeInTheDocument();
    expect(screen.getByLabelText("Tabla de la fuente dinámica")).toBeDisabled();
    expect(screen.getByLabelText("Columna ID")).toBeDisabled();
  });
});
