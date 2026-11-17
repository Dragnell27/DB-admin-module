/**
 * Schemas Zod de las plantillas de conexión (connection-templates). Replican la
 * validación del backend (internal/connections): nombre no vacío, al menos un
 * campo, sin claves duplicadas, role del conjunto cerrado del tipo o vacío, y campos
 * FIJOS con valor al crear.
 */
import { z } from "zod";

import { FIELD_ROLES_BY_KIND } from "@/features/connections/types";

/** Rol de un campo; su pertenencia al conjunto cerrado del tipo se valida en el superRefine. */
const roleSchema = z.string();

/** Un campo de la plantilla (estructura, sin valor). */
export const templateFieldSchema = z.object({
  key: z.string().trim().min(1, "La clave del campo es obligatoria"),
  kind: z.enum(["fixed", "variable"]),
  role: roleSchema.optional(),
  required: z.boolean().optional(),
  suggested: z.string().optional(),
});

/**
 * Esquema de crear/editar. `forCreate` activa la regla de FIJO-con-valor: en
 * creación un campo FIJO necesita un valor en `fixedValues`; en edición un FIJO
 * vacío conserva el previo (validado server-side contra el bundle descifrado).
 */
export function connectionTemplateSchema(forCreate: boolean) {
  return z
    .object({
      name: z.string().trim().min(1, "El nombre de la plantilla es obligatorio"),
      kind: z.enum(["postgres", "dynamodb"]).default("postgres"),
      fields: z.array(templateFieldSchema).min(1, "Agrega al menos un campo"),
      fixedValues: z.record(z.string()),
    })
    .superRefine((data, ctx) => {
      // Claves únicas.
      const seen = new Set<string>();
      data.fields.forEach((f, i) => {
        const key = f.key.trim();
        if (seen.has(key)) {
          ctx.addIssue({
            code: z.ZodIssueCode.custom,
            message: `Clave duplicada "${key}"`,
            path: ["fields", i, "key"],
          });
        }
        seen.add(key);
      });
      // Rol vacío (option) o del conjunto cerrado del tipo de plantilla.
      const allowedRoles: ReadonlyArray<string> = FIELD_ROLES_BY_KIND[data.kind];
      data.fields.forEach((f, i) => {
        if (f.role && !allowedRoles.includes(f.role)) {
          ctx.addIssue({
            code: z.ZodIssueCode.custom,
            message: `Rol inválido "${f.role}" para el tipo de plantilla`,
            path: ["fields", i, "role"],
          });
        }
      });
      // En creación, cada FIJO necesita valor.
      if (forCreate) {
        data.fields.forEach((f, i) => {
          if (f.kind === "fixed" && (data.fixedValues[f.key] ?? "").trim() === "") {
            ctx.addIssue({
              code: z.ZodIssueCode.custom,
              message: `El campo fijo "${f.key}" requiere un valor`,
              path: ["fields", i, "key"],
            });
          }
        });
      }
    });
}

export type ConnectionTemplateFormInput = z.infer<ReturnType<typeof connectionTemplateSchema>>;
