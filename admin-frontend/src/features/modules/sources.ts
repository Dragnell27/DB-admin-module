/**
 * Orígenes de datos del constructor de módulos. `SOURCE_OPTIONS` es el catálogo
 * completo; `ENABLED_SOURCES` es el subconjunto que el asistente permite elegir
 * hoy.
 */
import type { SourceType } from "@/features/modules/types";

export const SOURCE_OPTIONS: ReadonlyArray<{ value: SourceType; label: string }> = [
  { value: "postgres", label: "PostgreSQL" },
  { value: "dynamodb", label: "Amazon DynamoDB" },
];

/** Orígenes que el asistente permite elegir. */
export const ENABLED_SOURCES: ReadonlyArray<SourceType> = ["postgres"];

/** Normaliza un valor del backend a SourceType; cualquier valor desconocido es "postgres". */
export function toSourceType(raw: unknown): SourceType {
  return SOURCE_OPTIONS.some((o) => o.value === raw) ? (raw as SourceType) : "postgres";
}
