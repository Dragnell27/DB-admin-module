# Scroll a la acción nueva (constructor de módulos)

**Cambio:** `admin-frontend/src/features/modules/components/wizard-sections.tsx`, `ActionsSection`.
- `addAction` guarda el `uid` de la acción creada en un estado local (`addedUid`).
- Un `useEffect([addedUid])` busca la tarjeta (`data-action-uid`) dentro de un ref de la lista y hace `scrollIntoView({block:"center"})`. El comportamiento es `smooth`, o `auto` si `prefers-reduced-motion: reduce`. Después enfoca el primer input (Clave) con `preventScroll`.
- Resalte: `ring-2 ring-primary ring-offset-background` durante 1.8 s. Usa tokens de tema, así que sirve en claro y oscuro. Lleva `motion-reduce:transition-none`.
- No se dispara al hidratar un módulo existente ni en cada render, solo al pulsar «+ Acción».
- Import nuevo: `cn`. Sin librerías nuevas. `schema.ts` sin cambios.

**Alcance:** solo acciones. Campos de acción, opciones y filtros usan otros handlers (`addField`, `addOption`) y filas colapsables distintas, no comparten el patrón. Posible extensión: aplicar lo mismo en `addField`.

**Verificación**
- `tsc --noEmit`: OK. Vitest `features/modules`: 333 pasan, 11 omitidos.
- Navegador (build de producción en 3002, API 8083, módulo `medios-de-pago` con 3 acciones): con scroll en 0, al añadir la 4.ª el contenedor pasó a scrollTop 1245. La tarjeta quedó con top 227 y bottom 606, dentro del contenedor (174–655). Tuvo ring, el foco quedó en un INPUT de la tarjeta, y el ring desapareció a los 2 s.
- Nota: `NEXT_PUBLIC_ADMIN_API_URL` se fija en el build, y `.env.local` apunta a 8081. Se compiló con la variable en 8083 para no tocar la API del usuario.
- Procesos en 8083 y 3002 detenidos. No se tocó 8081/3000/8082/3001.

**Impacto (cero código muerto)**
- Archivos tocados: `wizard-sections.tsx` (y este informe).
- Funciones borradas: ninguna. No quedó nada sin uso.
- Imports limpiados: ninguno sobraba. Se añadió `cn`.
